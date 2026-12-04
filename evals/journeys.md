# Evals de `/cthulhu`

## G1 · Tabla de recorridos

Desde la raíz del repositorio, el siguiente check estático exige las tres filas y un encabezado de modos. La entrada que las reúne es `/cthulhu`.

```bash
rows=$(grep -cE '^\| \*\*(Learning|Architect|Factory)\*\* \|' skills/cthulhu/SKILL.md)
headings=$(grep -c '^## .*Modes' skills/cthulhu/SKILL.md)
printf 'G1: %s %s (esperado: 3 1)\n' "$rows" "$headings"
test "$rows $headings" = '3 1'
```
