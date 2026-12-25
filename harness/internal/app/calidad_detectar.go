package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Propuesto es un control leído de un archivo del proyecto. Nadie lo ha ejecutado ni declarado.
type Propuesto struct {
	Control
	Origen string `json:"origen"`
}

// El orden es el de menor a mayor coste. Los nombres de cada clase son los habituales.
var clasesControl = []struct {
	nombre  string
	ordenes []string
}{
	{"tipos", []string{"typecheck", "type-check", "types", "tipos"}},
	{"lint", []string{"lint", "vet"}},
	{"pruebas", []string{"test", "tests", "pruebas"}},
	{"compilación", []string{"build", "compilar"}},
	{"secretos", []string{"secrets", "secretos", "gitleaks"}},
}

var objetivoMake = regexp.MustCompile(`(?m)^([A-Za-z0-9][A-Za-z0-9_-]*)[ \t]*::?(?:[^=]|$)`)

// DetectarControles lee Makefile, package.json, go.mod y pyproject.toml en la raíz y en sus
// carpetas directas. No ejecuta nada ni guarda nada.
func DetectarControles(raiz string) ([]Propuesto, error) {
	dirs := []string{"."}
	hijos, err := os.ReadDir(raiz)
	if err != nil {
		return nil, err
	}
	for _, h := range hijos {
		if h.IsDir() && !strings.HasPrefix(h.Name(), ".") && !slices.Contains([]string{"node_modules", "vendor", "dist", "build", "venv", "testdata"}, h.Name()) {
			dirs = append(dirs, h.Name())
		}
	}
	antes, grupos := []Propuesto{}, make([][]Propuesto, len(clasesControl))
	porMake := map[string]bool{} // el Makefile de la raíz suele llamar a lo de dentro
	for _, d := range dirs {
		existe := func(n string) bool { _, err := os.Stat(filepath.Join(raiz, d, n)); return err == nil }
		leer := func(n string) string { raw, _ := os.ReadFile(filepath.Join(raiz, d, n)); return string(raw) }
		visto := map[string]bool{}
		nuevo := func(clase, origen string, argv ...string) Propuesto {
			nombre := clase
			if d != "." {
				nombre += " " + d
			}
			return Propuesto{Control{nombre, argv, true}, filepath.Join(d, origen)}
		}
		poner := func(clase, origen string, argv ...string) {
			if visto[clase] || porMake[clase] {
				return
			}
			visto[clase] = true
			i := 0
			for clasesControl[i].nombre != clase {
				i++
			}
			grupos[i] = append(grupos[i], nuevo(clase, origen, argv...))
		}
		for _, archivo := range []string{"GNUmakefile", "makefile", "Makefile"} {
			if !existe(archivo) {
				continue
			}
			hay := map[string]bool{}
			for _, m := range objetivoMake.FindAllStringSubmatch(leer(archivo), -1) {
				hay[m[1]] = true
			}
			for _, c := range clasesControl {
				for _, o := range c.ordenes {
					if hay[o] {
						argv := []string{"make", o}
						if d != "." {
							argv = []string{"make", "-C", d, o}
						}
						poner(c.nombre, archivo, argv...)
					}
				}
			}
			break
		}
		if existe("package.json") {
			var pkg struct {
				Scripts map[string]string `json:"scripts"`
			}
			_ = json.Unmarshal([]byte(leer("package.json")), &pkg)
			gestor, instalar := "npm", []string{"npm", "ci"}
			switch {
			case existe("pnpm-lock.yaml"):
				gestor, instalar = "pnpm", []string{"pnpm", "install", "--frozen-lockfile"}
			case existe("yarn.lock"):
				gestor, instalar = "yarn", []string{"yarn", "install", "--frozen-lockfile"}
			case !existe("package-lock.json"):
				instalar = []string{"npm", "install", "--no-package-lock"}
			}
			en := func(argv ...string) []string {
				if d == "." {
					return argv
				}
				opcion := map[string]string{"npm": "--prefix", "pnpm": "--dir", "yarn": "--cwd"}[gestor]
				return append([]string{gestor, opcion, d}, argv[1:]...)
			}
			hubo := false
			for _, c := range clasesControl {
				for _, o := range c.ordenes {
					if s := pkg.Scripts[o]; s != "" && !strings.Contains(s, "no test specified") {
						hubo = true
						poner(c.nombre, "package.json", en(gestor, "run", o)...)
					}
				}
			}
			if hubo { // la copia limpia llega sin node_modules
				antes = append(antes, nuevo("dependencias", "package.json", en(instalar...)...))
			}
		}
		if existe("go.mod") {
			ir := func(argv ...string) []string {
				if d == "." {
					return append([]string{"go"}, argv...)
				}
				return append([]string{"go", "-C", d}, argv...)
			}
			poner("lint", "go.mod", ir("vet", "./...")...)
			poner("pruebas", "go.mod", ir("test", "./...")...)
			poner("compilación", "go.mod", ir("build", "./...")...)
		}
		if t := leer("pyproject.toml"); t != "" {
			if strings.Contains(t, "[tool.mypy") {
				poner("tipos", "pyproject.toml", "mypy", d)
			}
			if strings.Contains(t, "[tool.ruff") {
				poner("lint", "pyproject.toml", "ruff", "check", d)
			}
			if strings.Contains(t, "pytest") {
				poner("pruebas", "pyproject.toml", "python3", "-m", "pytest", d)
			}
		}
		if d == "." {
			for _, g := range grupos {
				for _, p := range g {
					if p.Comando[0] == "make" {
						porMake[p.Nombre] = true
					}
				}
			}
		}
	}
	return append(antes, slices.Concat(grupos...)...), nil
}
