//go:build !js

package main

import "github.com/chrplr/goxpyriment/control"

// uploadResults ne fait rien hors navigateur : goxpyriment enregistre le CSV
// et le fichier d'information dans ~/goxpy_data (ou $GOXPY_DATA) à exp.End().
func uploadResults(*control.Experiment, bool) {}
