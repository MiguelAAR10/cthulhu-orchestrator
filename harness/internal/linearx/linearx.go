// Package linearx lee de la API de Linear. Solo consulta: no hay aquí ninguna mutación.
package linearx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	Clave     = "LINEAR_API_KEY"
	servidor  = "https://api.linear.app/graphql"
	limite    = 30 * time.Second
	maxCuerpo = 16 << 20
)

var (
	ErrSinClave     = errors.New("falta la variable " + Clave + ". El responsable la crea en Linear (Settings, Security & access, Personal API keys, solo lectura) y la exporta en su terminal. Sin ella, cuéntame la necesidad aquí y seguimos igual")
	ErrClave        = errors.New("Linear no acepta la clave de " + Clave + ": está mal copiada, caducó o se retiró")
	ErrSinRespuesta = errors.New("Linear no respondió. No se sabe si hay cambios, inténtalo luego")
	ErrNoExiste     = errors.New("Linear no encuentra eso: no existe o la clave no tiene permiso para verlo")
)

// destino es Linear. Para ensayar sin red admite otro servidor, pero solo de esta misma máquina:
// la clave no puede acabar en un sitio ajeno.
func destino() (string, error) {
	v := os.Getenv("CTHULHU_LINEAR_URL")
	if v == "" {
		return servidor, nil
	}
	u, err := url.Parse(v)
	if err != nil || u.Scheme != "http" || u.User != nil || !net.ParseIP(u.Hostname()).IsLoopback() {
		return "", errors.New("CTHULHU_LINEAR_URL solo admite http en esta misma máquina, por ejemplo http://127.0.0.1:PUERTO")
	}
	return v, nil
}

// Consultar envía una consulta y deja sus datos en dest. Ningún error repite lo que contestó el
// servidor, que podría llevar la clave.
func Consultar(ctx context.Context, plazo time.Duration, consulta string, vars map[string]any, dest any) error {
	if !strings.HasPrefix(consulta, "query") {
		return errors.New("entrada solo lee")
	}
	clave := strings.TrimSpace(os.Getenv(Clave))
	if clave == "" {
		return ErrSinClave
	}
	if strings.ContainsFunc(clave, func(r rune) bool { return r <= ' ' || r > '~' }) {
		return errors.New(Clave + " tiene espacios o caracteres raros, cópiala otra vez")
	}
	a, err := destino()
	if err != nil {
		return err
	}
	cuerpo, err := json.Marshal(map[string]any{"query": consulta, "variables": vars})
	if err != nil {
		return err
	}
	if plazo <= 0 {
		plazo = limite
	}
	ctx, cancel := context.WithTimeout(ctx, plazo)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a, bytes.NewReader(cuerpo))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", clave) // las claves personales van sin «Bearer»
	c := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, err := c.Do(req)
	if err != nil {
		return ErrSinRespuesta
	}
	defer r.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxCuerpo+1))
	if err != nil {
		return ErrSinRespuesta
	}
	if len(raw) > maxCuerpo {
		return errors.New("Linear respondió demasiado")
	}
	var v struct {
		Data   json.RawMessage
		Errors []struct {
			Message    string
			Extensions struct{ Code, Type string }
		}
	}
	legible := json.Unmarshal(raw, &v) == nil
	codigo := ""
	if len(v.Errors) > 0 {
		codigo = strings.ToUpper(v.Errors[0].Extensions.Code)
	}
	switch {
	case r.StatusCode == http.StatusTooManyRequests || codigo == "RATELIMITED":
		return errors.New("Linear pide esperar: se alcanzó su límite de consultas. Inténtalo más tarde")
	case r.StatusCode == http.StatusUnauthorized || r.StatusCode == http.StatusForbidden || codigo == "AUTHENTICATION_ERROR":
		return ErrClave
	case len(v.Errors) > 0 && strings.HasPrefix(v.Errors[0].Message, "Entity not found"):
		return ErrNoExiste
	case len(v.Errors) > 0:
		return errors.New("Linear rechazó la consulta")
	case r.StatusCode != http.StatusOK:
		return fmt.Errorf("Linear respondió con el código %d", r.StatusCode)
	case !legible || len(v.Data) == 0 || json.Unmarshal(v.Data, dest) != nil:
		return errors.New("Linear respondió algo ilegible")
	}
	return nil
}
