package cli

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"sync"
	"time"

	"orq/internal/app"
)

// rutaEnvioAtena es la única escritura del Studio: un mensaje a la sesión de Atena del proyecto.
const rutaEnvioAtena = "/api/atena/enviar"

// cadaEnvioAtena es lo menos que pasa entre dos envíos.
const cadaEnvioAtena = 3 * time.Second

// envioAtena guarda el token de este arranque y cuándo fue el último envío. El token nunca va en
// una respuesta del servidor: solo en el enlace que se imprime al arrancar (#llave=…, el fragmento
// no llega al servidor) y en un archivo 0600 del estado del usuario, que la caja no monta.
type envioAtena struct {
	token  string
	mu     sync.Mutex
	ultimo time.Time
	ahora  func() time.Time
	enviar func(r *http.Request, raiz, texto string) (string, error) // se cambia en pruebas
}

func nuevoEnvioAtena() *envioAtena {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("sin aleatoriedad para el token del Studio: " + err.Error())
	}
	return &envioAtena{token: hex.EncodeToString(b[:]), ahora: time.Now,
		enviar: func(r *http.Request, raiz, texto string) (string, error) {
			return app.EnviarAAtena(r.Context(), raiz, texto)
		}}
}

// enlace es la dirección con la llave en el fragmento: lo único que permite enviar.
func (e *envioAtena) enlace(addr string) string {
	return "http://" + addr + "/estudio/#llave=" + e.token
}

func responderEnvio(w http.ResponseWriter, codigo int, v map[string]any) {
	h := w.Header()
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(v)
}

// servir atiende POST /api/atena/enviar. Host ya viene comprobado por studioHandler; aquí se exigen
// método, Origin exacto del mismo Host, token de este arranque (en tiempo constante), JSON y texto
// válido. raiz da la carpeta del proyecto elegido; vacía si no hay uno.
func (e *envioAtena) servir(w http.ResponseWriter, r *http.Request, raiz func() (string, error)) {
	fallo := func(codigo int, motivo string) {
		responderEnvio(w, codigo, map[string]any{"enviado": false, "error": motivo})
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		fallo(http.StatusMethodNotAllowed, "solo POST")
		return
	}
	if r.Header.Get("Origin") != "http://"+r.Host {
		fallo(http.StatusForbidden, "origen ajeno")
		return
	}
	if t := r.Header.Get("X-Studio-Token"); t == "" || subtle.ConstantTimeCompare([]byte(t), []byte(e.token)) != 1 {
		fallo(http.StatusForbidden, "falta la llave: abre el Studio con tu enlace (cthulhu studio enlace)")
		return
	}
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		fallo(http.StatusUnsupportedMediaType, "se espera application/json")
		return
	}
	var cuerpo struct {
		Texto string `json:"texto"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cuerpo); err != nil || dec.More() {
		fallo(http.StatusBadRequest, "cuerpo no válido: se espera {\"texto\": \"…\"}")
		return
	}
	if err := app.ValidarMensajeAtena(cuerpo.Texto); err != nil {
		fallo(http.StatusBadRequest, err.Error())
		return
	}
	carpeta, err := raiz()
	if err != nil {
		fallo(http.StatusBadRequest, err.Error())
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock() // un envío a la vez
	if ahora := e.ahora(); !e.ultimo.IsZero() && ahora.Sub(e.ultimo) < cadaEnvioAtena {
		fallo(http.StatusTooManyRequests, "espera unos segundos: un envío cada 3 s")
		return
	}
	e.ultimo = e.ahora()
	sesion, err := e.enviar(r, carpeta, cuerpo.Texto)
	switch {
	case errors.Is(err, app.ErrSinAtena):
		fallo(http.StatusConflict, err.Error())
	case errors.Is(err, app.ErrMensajeAtena):
		fallo(http.StatusBadRequest, err.Error())
	case errors.Is(err, app.ErrQuizasAtena): // Herdr falló o venció tras empezar: no se sabe
		responderEnvio(w, http.StatusAccepted, map[string]any{"enviado": nil, "desconocido": true, "sesion": sesion, "error": err.Error()})
	case err != nil && sesion != "": // llegó, pero el diario falló
		responderEnvio(w, http.StatusOK, map[string]any{"enviado": true, "sesion": sesion, "aviso": err.Error()})
	case err != nil:
		fallo(http.StatusBadGateway, "Herdr no lo entregó: "+err.Error())
	default:
		responderEnvio(w, http.StatusOK, map[string]any{"enviado": true, "sesion": sesion})
	}
}
