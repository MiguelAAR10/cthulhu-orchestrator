package app

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"orq/internal/linearx"
)

// Las tareas de Linear entran con el mismo contrato que los issues de GitHub: se leen, se enlazan
// con su huella y su texto es un dato, nunca una orden.

const maxPaginasLinear = 20

var claveLinear = regexp.MustCompile(`^[A-Z][A-Z0-9]*-[1-9][0-9]*$`)

const camposLinear = `identifier number title url updatedAt state { type } creator { displayName } labels(first: 50) { nodes { name } }`

type tareaLinear struct {
	Identifier, Title, URL, UpdatedAt string
	Number                            int
	Description                       string
	State                             struct{ Type string }
	Creator                           *struct{ DisplayName string }
	Labels                            struct{ Nodes []struct{ Name string } }
	Comments                          struct {
		Nodes []struct {
			ID, Body, CreatedAt string
			User                *struct{ DisplayName string }
		}
		PageInfo struct {
			HasNextPage bool
			EndCursor   string
		}
	}
}

// ClaveLinear acepta la clave en minúsculas y la da como la escribe Linear.
func ClaveLinear(id string) (string, bool) {
	id = strings.ToUpper(strings.TrimSpace(id))
	return id, claveLinear.MatchString(id)
}

// tarea comprueba la respuesta y la pasa a la forma común. La dirección se queda sin el título, que
// Linear añade al final y cambia con él.
func (t tareaLinear) tarea() (issueGH, error) {
	g := issueGH{Clave: t.Identifier, Number: t.Number, Title: t.Title, Body: t.Description, UpdatedAt: t.UpdatedAt, State: "open"}
	u, err := url.Parse(t.URL)
	if err != nil || u.Scheme != "https" || u.Host != "linear.app" || !claveLinear.MatchString(t.Identifier) || t.Number < 1 {
		return g, errors.New("Linear devolvió una tarea sin clave o enlace reconocibles")
	}
	p := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(p) < 3 || p[1] != "issue" || p[2] != t.Identifier || !regexp.MustCompile(`^[a-zA-Z0-9._-]+$`).MatchString(p[0]) {
		return g, errors.New("Linear devolvió una tarea sin clave o enlace reconocibles")
	}
	g.URL = "https://linear.app/" + strings.Join(p[:3], "/")
	if slices.Contains([]string{"completed", "canceled", "duplicate"}, t.State.Type) {
		g.State = "closed"
	}
	if t.Creator != nil {
		g.Author.Login = t.Creator.DisplayName
	}
	for _, l := range t.Labels.Nodes {
		g.Labels = append(g.Labels, struct{ Name string }{l.Name})
	}
	return g, nil
}

func (s Encargos) ListarLinear() (LecturaIssues, error) {
	out := LecturaIssues{Aviso: avisoIssue, Issues: []IssueGitHub{}}
	var d struct {
		Issues struct{ Nodes []tareaLinear }
	}
	err := linearx.Consultar(context.Background(), 0, `query Tareas($n: Int!) { issues(first: $n, orderBy: updatedAt, filter: { state: { type: { nin: ["completed", "canceled", "duplicate"] } } }) { nodes { `+camposLinear+` } } }`, map[string]any{"n": maxIssues + 1}, &d)
	if err != nil {
		return out, err
	}
	ts := d.Issues.Nodes
	if len(ts) > maxIssues {
		ts, out.HayMas = ts[:maxIssues], true
	}
	for _, t := range ts {
		g, err := t.tarea()
		if err != nil {
			return out, err
		}
		i := g.issue()
		if i.Tarjetas, err = s.usosDe(g.URL, g.UpdatedAt, ""); err != nil {
			return out, err
		}
		out.Issues = append(out.Issues, i)
	}
	return out, nil
}

// verLinear trae la tarea con todos sus comentarios, en orden fijo para que la huella no dependa
// del orden en que Linear los dé.
func verLinear(id string, plazo time.Duration) (issueGH, error) {
	if plazo <= 0 {
		plazo = time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), plazo)
	defer cancel()
	var t tareaLinear
	var despues any
	for pagina := 0; ; pagina++ {
		if pagina == maxPaginasLinear {
			return issueGH{}, errors.New("la tarea " + id + " tiene demasiados comentarios para leerla entera")
		}
		var d struct{ Issue *tareaLinear }
		err := linearx.Consultar(ctx, plazo, `query Tarea($id: String!, $despues: String) { issue(id: $id) { `+camposLinear+` description comments(first: 100, after: $despues) { nodes { id body createdAt user { displayName } } pageInfo { hasNextPage endCursor } } } }`, map[string]any{"id": id, "despues": despues}, &d)
		if err != nil {
			return issueGH{}, err
		}
		if d.Issue == nil {
			return issueGH{}, linearx.ErrNoExiste
		}
		previos := t.Comments.Nodes
		t = *d.Issue
		t.Comments.Nodes = append(previos, t.Comments.Nodes...)
		if !t.Comments.PageInfo.HasNextPage {
			break
		}
		if t.Comments.PageInfo.EndCursor == "" {
			return issueGH{}, errors.New("Linear cortó los comentarios a medias")
		}
		despues = t.Comments.PageInfo.EndCursor
	}
	g, err := t.tarea()
	if err != nil {
		return g, err
	}
	if g.Clave != id {
		return g, errors.New("la tarea " + id + " ahora se llama " + g.Clave + ", léela con esa clave")
	}
	slices.SortFunc(t.Comments.Nodes, func(a, b struct {
		ID, Body, CreatedAt string
		User                *struct{ DisplayName string }
	}) int {
		return strings.Compare(a.CreatedAt+a.ID, b.CreatedAt+b.ID)
	})
	for _, c := range t.Comments.Nodes {
		v := comentarioGH{Body: c.Body}
		if c.User != nil {
			v.Author.Login = c.User.DisplayName
		}
		g.Comments = append(g.Comments, v)
	}
	return g, nil
}

func (s Encargos) LeerLinear(id string) (LecturaIssues, error) {
	g, err := verLinear(id, 0)
	if err != nil {
		return LecturaIssues{Aviso: avisoIssue, Issues: []IssueGitHub{}}, err
	}
	return s.lectura(g)
}

// verFuente relee lo que enlaza una tarjeta, esté donde esté.
func (s Encargos) verFuente(f FuenteTarjeta, plazo time.Duration) (issueGH, error) {
	if f.Tipo == "linear" {
		return verLinear(f.Clave, plazo)
	}
	return s.verGitHub(f.Numero, plazo)
}
