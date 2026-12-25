package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"unicode/utf8"

	"orq/internal/app"
	"orq/internal/state"
)

const productUsage = "  orq2 producto [--modelo FILE|-] [--topic TAG] [--retomar [--pendientes] | --guardar [--contexto SHA]]   mapa local del commit actual\n"

const maxProductBytes = 256 << 10

func runProduct(args []string, in io.Reader, out, errs io.Writer) int {
	fs := flag.NewFlagSet("producto", flag.ContinueOnError)
	fs.SetOutput(errs)
	file := fs.String("modelo", "", "archivo JSON del analista o - para stdin")
	topic := fs.String("topic", "", "etiqueta autorizada del Brain vinculado")
	save := fs.Bool("guardar", false, "conservar una lectura privada en el estado local")
	resume := fs.Bool("retomar", false, "recuperar las afirmaciones cuyas fuentes sigan vigentes")
	pending := fs.Bool("pendientes", false, "con --retomar, incluir lo que decían las afirmaciones en duda")
	digest := fs.String("contexto", "", "huella de Brain usada al interpretar el producto")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		return 2
	}
	if (*save && *file == "") || (*resume && *file != "") || (*digest != "" && !*save) || (*pending && !*resume) {
		fmt.Fprintln(errs, "--guardar requiere --modelo. --retomar solo lee. Usa --contexto al guardar con Brain.")
		return 2
	}
	var raw []byte
	var err error
	switch *file {
	case "":
	case "-":
		raw, err = io.ReadAll(io.LimitReader(in, maxProductBytes+1))
	default:
		raw, err = readBoundedFile(*file, maxProductBytes)
	}
	if err != nil || (*file != "" && len(raw) == 0) {
		fmt.Fprintln(errs, "no se pudo leer el modelo de producto")
		return 2
	}
	var report app.ProductReport
	if *resume {
		report, err = resumeProduct(*topic)
		for i := range report.Review {
			if !*pending {
				report.Review[i].Text = ""
			}
		}
	} else {
		report, err = productReport(raw, *topic)
		if err == nil && *save {
			err = saveProduct(report, *topic, *digest)
		}
	}
	if err != nil {
		fmt.Fprintln(errs, err)
		return 2
	}
	if err := json.NewEncoder(out).Encode(report); err != nil {
		fmt.Fprintln(errs, err)
		return 2
	}
	return 0
}

func productReport(raw []byte, topic string) (app.ProductReport, error) {
	var model *app.ProductModel
	if raw != nil {
		model = &app.ProductModel{}
		d := json.NewDecoder(bytes.NewReader(raw))
		d.DisallowUnknownFields()
		if len(raw) > maxProductBytes || !utf8.Valid(raw) || d.Decode(model) != nil || d.Decode(new(any)) != io.EOF {
			return app.ProductReport{}, fmt.Errorf("modelo JSON inválido (máximo 256 KiB)")
		}
	}
	var selection brainSelection
	cards := map[string]string{}
	if topic != "" {
		args, err := brainArgs(topic)
		if err != nil || len(args) == 0 {
			return app.ProductReport{}, fmt.Errorf("Brain no vinculado o inválido. Omite --topic para una lectura local")
		}
		selection, err = brainByTopic(args[1], args[3], topic)
		if err != nil || selection.Blocked != "" {
			return app.ProductReport{}, fmt.Errorf("selección de Brain incompleta. Revisa la etiqueta y las decisiones vigentes")
		}
		for _, m := range selection.Cards {
			cards[m.path] = m.digest
		}
	}
	// A claim may cite a selected card with kind "brain": then only that claim depends on it.
	report, err := app.ReadProductBrain(model, cards)
	if err != nil {
		// Keep the resolved identity for Studio if inventory enumeration fails.
		return report, err
	}
	if topic == "" {
		return report, nil
	}
	report.BrainDigest = selection.Digest
	report.BrainContext = selection.Render()
	for _, m := range selection.Cards {
		report.Brain = append(report.Brain, m.path)
	}
	return report, nil
}

// Share the local identity marker across worktrees, never across fresh clones.
// A topic and the local-only view have separate slots. No read creates state.
func productPath(topic string, create bool) (string, error) {
	id, err := brainBindingPath(create)
	if err != nil || id == "" {
		return "", err
	}
	key := sha256.Sum256([]byte(filepath.Base(id) + "\x00" + topic))
	return filepath.Join(state.Dir(), "producto", fmt.Sprintf("%x.json", key)), nil
}

func saveProduct(report app.ProductReport, topic, digest string) error {
	if digest != report.BrainDigest {
		return fmt.Errorf("falta la huella vigente de Brain. Vuelve a leer el tema y comprueba sus decisiones")
	}
	path, err := productPath(topic, true)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	// The general atomic writer publishes mode 0644. Keep analyst text private.
	f, err := os.CreateTemp(dir, ".map-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(report.Snapshot())
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func resumeProduct(topic string) (app.ProductReport, error) {
	report, err := productReport(nil, topic)
	if err != nil {
		return report, err
	}
	path, err := productPath(topic, false)
	if err != nil || path == "" {
		return report, err
	}
	raw, err := readBoundedFile(path, 2<<20)
	if os.IsNotExist(err) {
		return report, nil
	}
	var snapshot app.ProductSnapshot
	if err != nil || json.Unmarshal(raw, &snapshot) != nil {
		return app.ProductReport{}, fmt.Errorf("mapa privado ilegible. Consulta el inventario sin --retomar")
	}
	if err := report.Resume(snapshot); err != nil {
		return app.ProductReport{}, err
	}
	return report, nil
}
