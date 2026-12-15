// Package modulo trae la ficha del módulo y su ícono, para que el servidor los publique tal como están en el repositorio.
package modulo

import _ "embed"

//go:embed sale.module.json
var Manifest []byte

//go:embed icon.png
var Icon []byte
