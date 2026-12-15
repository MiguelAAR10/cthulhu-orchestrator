package cli

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"unicode/utf8"

	"orq/internal/app"
)

const productUsage = "  orq2 producto [--modelo FILE|-] [--topic TAG]   mapa de producto en JSON, solo lectura del commit actual\n"

const maxProductBytes = 256 << 10

func runProduct(args []string, in io.Reader, out, errs io.Writer) int {
	fs := flag.NewFlagSet("producto", flag.ContinueOnError)
	fs.SetOutput(errs)
	file := fs.String("modelo", "", "archivo JSON del analista o - para stdin")
	topic := fs.String("topic", "", "etiqueta autorizada del Brain vinculado")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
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
	report, err := productReport(raw, *topic)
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
	report, err := app.ReadProduct(model)
	if err != nil {
		// Keep the resolved identity for Studio if inventory enumeration fails.
		return report, err
	}
	if topic == "" {
		return report, nil
	}
	args, err := brainArgs(topic)
	if err != nil || len(args) == 0 {
		return app.ProductReport{}, fmt.Errorf("Brain no vinculado o inválido. Omite --topic para una lectura local")
	}
	matches, owners, err := selectedBrain(args[1], args[3], topic)
	if err != nil || owners > brainCardLimit {
		return app.ProductReport{}, fmt.Errorf("selección de Brain incompleta. Revisa la etiqueta y las decisiones vigentes")
	}
	for _, m := range matches {
		report.Brain = append(report.Brain, m.path)
	}
	return report, nil
}
