//go:build js

// Envoi des données depuis le navigateur.
package main

import (
	"log"
	"strings"
	"syscall/js"

	"github.com/chrplr/goxpyriment/control"
)

// uploadResults confie le CSV et le fichier d'information de la session à la
// page de lancement (fonction JavaScript hssEnvoyerResultats, dans
// web/index.html), qui les envoie au script Google Apps Script et affiche
// l'écran de fin.
//
// goxpyriment garde ces deux fichiers en mémoire pendant toute la session
// (exp.Data.OutputFile.Buffer et exp.Data.InfoFile.Buffer) et, à exp.End(),
// les fait télécharger au participant dans un .zip. Si l'envoi réussit,
// exp.Data est mis à nil pour que ce téléchargement n'ait pas lieu ; s'il
// échoue, il sert de solution de secours (le participant peut envoyer le
// fichier à la main).
func uploadResults(exp *control.Experiment, complete bool) {
	if exp.Data == nil {
		return
	}
	send := js.Global().Get("hssEnvoyerResultats")
	if send.Type() != js.TypeFunction {
		log.Println("envoi : la page n'a pas de fonction hssEnvoyerResultats ; téléchargement du .zip à la place")
		return
	}
	exp.Data.WriteEndTime()
	csv := strings.Join(exp.Data.OutputFile.Buffer, "")
	info := strings.Join(exp.Data.InfoFile.Buffer, "")

	// hssEnvoyerResultats renvoie une promesse : on attend son résultat sur un
	// canal. La goroutine principale peut bloquer ici sans geler la page : le
	// planificateur Go rend la main au navigateur (comme results/jatos_wasm.go
	// dans goxpyriment).
	done := make(chan bool, 1)
	onResult := js.FuncOf(func(_ js.Value, args []js.Value) any {
		done <- len(args) > 0 && args[0].Truthy()
		return nil
	})
	onError := js.FuncOf(func(_ js.Value, args []js.Value) any {
		done <- false
		return nil
	})
	defer onResult.Release()
	defer onError.Release()

	send.Invoke(exp.Data.Subject.String(), csv, info, complete).Call("then", onResult, onError)
	if <-done {
		log.Println("envoi : données reçues par le serveur")
		exp.Data = nil // déjà envoyées : pas de téléchargement du .zip
		return
	}
	log.Println("envoi : échec ; téléchargement du .zip en secours")
}
