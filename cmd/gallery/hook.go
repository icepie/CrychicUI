//go:build crychic_legacy

//go:build !(js && wasm)

package main

import "github.com/icepie/CrychicUI/gallery"

func hook(*gallery.App) {}
