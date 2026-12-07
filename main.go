// Complétion visuelle : contributions des bords et des surfaces à l'unité.
//
// Deux fragments d'une forme dépassent de part et d'autre d'un rectangle bleu
// (l'occulteur). La figure est flashée ~150 ms puis masquée, et le
// participant répond si les deux fragments forment UNE forme continue qui
// passe derrière le rectangle (touche « continue ») ou deux formes distinctes
// (touche « discontinue »).
//
// Plan factoriel intra-sujet 2 × 2 :
//
//   - bords :   relatables (alignés) / non relatables (décalés) ;
//   - surface : texture identique / différente pour les deux fragments
//     (rayures / points, à luminance moyenne égale).
//
// La forme des fragments change à chaque essai (graine notée dans les
// données). Pour la question des contributions respectives des processus de
// bords (interpolation des contours) et de surface (similarité des surfaces)
// au jugement d'unité, voir :
//
//   - Kellman, P. J., & Shipley, T. F. (1991). A theory of visual
//     interpolation in object perception. Cognitive Psychology, 23, 141-221.
//   - Yin, C., Kellman, P. J., & Shipley, T. F. (1997). Surface completion
//     complements boundary interpolation in the visual integration of partly
//     occluded objects. Perception, 26, 1459-1479.
//   - Yin, C. (1998). A task-oriented taxonomy of visual completion.
//     Behavioral and Brain Sciences, 21(6).
//
// Lancement sur ordinateur (fenêtre 1024×768, participant 1) :
//
//	go run . -w -s 1
//	go run . -w -s 1 -reps 2          # pilote court : 8 + 8 essais
//
// Dans le navigateur, les options passent par l'adresse : ?s=1&reps=2.
package main

import (
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"runtime/debug"
	"sort"
	"time"

	"github.com/chrplr/goxpyriment/control"
	"github.com/chrplr/goxpyriment/design"
	"github.com/chrplr/goxpyriment/stimuli"
)

// ── Constantes ───────────────────────────────────────────────────────────────

const (
	expName = "completion-visuelle"

	logicalW, logicalH = 1024, 768 // espace de dessin, identique sur tous les écrans
	bgGray             = 32        // fond gris très sombre (aussi celui des images)

	fixSize, fixLineWidth = 20, 3
	fixMinMS, fixMaxMS    = 500, 800 // croix de fixation, durée tirée au hasard
	maskMS                = 200      // durée du masque
	itiMS                 = 700      // écran vide entre deux essais
	frameSamples          = 60       // images mesurées pour estimer la fréquence
)

// ── Options ──────────────────────────────────────────────────────────────────
//
// Déclarées au niveau du paquet, donc enregistrées avant que
// control.NewExperimentFromFlags n'appelle flag.Parse(). Dans le navigateur,
// goxpyriment les lit dans l'adresse de la page (?age=22-25&vision=normale…) :
// c'est ainsi que la page de lancement (web/index.html) transmet les réponses
// au questionnaire.

var (
	stimMSArg = flag.Int("stim", 150, "Durée du flash en ms (arrondie au nombre entier d'images le plus proche)")
	repsArg   = flag.Int("reps", 24, "Répétitions de chacune des 4 conditions dans le bloc principal")
	ageArg    = flag.String("age", "", "Tranche d'âge (transmise par la page de lancement)")
	visionArg = flag.String("vision", "", "Vision déclarée (transmise par la page de lancement)")
)

// ── Plan expérimental ────────────────────────────────────────────────────────

type condition struct {
	edges   string // "relatables" ou "non_relatables"
	surface string // "identique" ou "differente"
}

// conditions : les 4 cellules du plan 2 × 2.
var conditions = func() []condition {
	var cs []condition
	for _, e := range []string{"relatables", "non_relatables"} {
		for _, s := range []string{"identique", "differente"} {
			cs = append(cs, condition{e, s})
		}
	}
	return cs
}()

type trial struct {
	phase string // "entrainement" ou "test"
	condition
	left, right surface
	seed        uint64 // graine de la forme : newFigure(seed, relatable) la redessine
}

// surfacesFor renvoie les surfaces des fragments gauche et droit. variant
// (0 ou 1) équilibre, au fil des répétitions, quelle texture est utilisée
// (rayures ou points) et de quel côté elle se trouve.
func surfacesFor(c condition, variant int) (surface, surface) {
	a, b := surfRayures, surfPoints
	if variant == 1 {
		a, b = b, a
	}
	if c.surface == "identique" {
		return a, a
	}
	return a, b
}

// buildTrials croise les 4 conditions avec reps répétitions, dans un ordre
// aléatoire. Les graines tiennent sur 53 bits, pour rester exactes une fois
// lues comme nombres par R ou pandas.
func buildTrials(phase string, reps int, rng *rand.Rand) []trial {
	var ts []trial
	for rep := 0; rep < reps; rep++ {
		for _, c := range conditions {
			variant := rep % 2
			if reps == 1 {
				variant = rng.IntN(2)
			}
			l, r := surfacesFor(c, variant)
			ts = append(ts, trial{phase: phase, condition: c, left: l, right: r, seed: rng.Uint64() >> 11})
		}
	}
	design.ShuffleList(ts)
	return ts
}

// ── Timing ───────────────────────────────────────────────────────────────────

// framesFor convertit une durée en ms en nombre entier d'images (au moins 1).
func framesFor(ms int, frameDur time.Duration) int {
	if frameDur <= 0 {
		return 1
	}
	n := int((time.Duration(ms)*time.Millisecond + frameDur/2) / frameDur)
	return max(n, 1)
}

// measureFrameDuration mesure la durée réelle d'une image (médiane de
// frameSamples intervalles entre affichages). Dans un navigateur, la fréquence
// de l'écran n'est pas connue à l'avance : goxpyriment suppose 60 Hz, alors
// qu'un écran à 120 ou 144 Hz diviserait par deux la durée du flash.
func measureFrameDuration(exp *control.Experiment) (time.Duration, error) {
	stamps := make([]uint64, 0, frameSamples+1)
	for i := 0; i <= frameSamples; i++ {
		if err := exp.Screen.Clear(); err != nil {
			return 0, err
		}
		ts, err := exp.Screen.FlipTS()
		if err != nil {
			return 0, err
		}
		stamps = append(stamps, ts)
	}
	d := make([]float64, 0, frameSamples)
	for i := 1; i < len(stamps); i++ {
		d = append(d, float64(stamps[i]-stamps[i-1]))
	}
	sort.Float64s(d)
	return time.Duration(d[len(d)/2]), nil
}

func ms(ns uint64) float64 { return math.Round(float64(ns)/1e5) / 10 } // ns → ms, 1 décimale

// clearKeys vide la file d'événements avant le flash.
//
// Un seul exp.Keyboard.Clear() ne suffit pas. SDL3 arrête chaque série
// d'appels à PollEvent sur un marqueur (« poll sentinel ») placé en fin de
// file au début de la série. Or exp.Keyboard.GetKeyEventTS (via
// exp.PollEvents) s'interrompt dès la première touche, laissant ce marqueur
// dans la file : les touches pressées ensuite, pendant l'intervalle
// inter-essais, se rangent derrière lui. Clear() s'arrête au marqueur et les
// laisse ; l'essai suivant les prenait alors pour la réponse (temps de réponse
// négatifs, constaté dans le navigateur). Un second Clear() commence une
// nouvelle série, dont le marqueur est bien en fin de file.
func clearKeys(exp *control.Experiment) {
	exp.Keyboard.Clear()
	exp.Keyboard.Clear()
}

// ── Textes (affichés par goxpyriment) ────────────────────────────────────────

const instructions1 = `Bienvenue !

À chaque essai, une figure apparaît très brièvement au centre de l'écran : un rectangle bleu posé devant une forme, dont on voit un morceau à gauche et un morceau à droite du rectangle.

Votre tâche est de dire si ces deux morceaux vous semblent former :

  - UNE SEULE forme, CONTINUE, qui passe derrière le rectangle,
  - ou DEUX formes distinctes : DISCONTINUE.

Il n'y a pas de bonne ou de mauvaise réponse : répondez selon votre première impression.

Appuyez sur ESPACE pour continuer.`

const instructions2 = `Déroulement d'un essai :

  1. une croix apparaît au centre : regardez-la ;
  2. la figure est flashée, puis remplacée par un motif brouillé ;
  3. répondez avec le clavier :

        à GAUCHE, touche %s  =  CONTINUE (une seule forme)
        à DROITE, touche %s  =  DISCONTINUE (deux formes)

Gardez l'index gauche sur F et l'index droit sur J pendant toute l'expérience.

Pour commencer, %d essais d'entraînement.

Appuyez sur ESPACE pour commencer l'entraînement.`

const instructionsMain = `L'entraînement est terminé.

L'expérience compte maintenant %d essais, avec une pause au milieu.

Rappel :   %s = CONTINUE     %s = DISCONTINUE

Appuyez sur ESPACE pour commencer.`

const pauseText = `Pause (%d essais sur %d).

Reposez vos yeux quelques instants.

Rappel :   %s = CONTINUE     %s = DISCONTINUE

Appuyez sur ESPACE pour reprendre.`

const promptText = "CONTINUE ou DISCONTINUE ?\n\n%s = continue                    %s = discontinue"

// showExemples affiche les deux exemples, côte à côte : une figure continue à
// gauche (touche de « continue »), une discontinue à droite. Image fixe, sans
// temps limité : elle reste à l'écran jusqu'à ce que le participant appuie sur
// ESPACE, comme pour une consigne.
func showExemples(exp *control.Experiment, contName, discName string) error {
	continu, discontinu := renderExemples()
	pngContinu, err := encodePNG(continu)
	if err != nil {
		return fmt.Errorf("image d'exemple : %w", err)
	}
	pngDiscontinu, err := encodePNG(discontinu)
	if err != nil {
		return fmt.Errorf("image d'exemple : %w", err)
	}

	const dx, y = 240, 20 // centres des deux exemples (à gauche et à droite)
	stims := []stimuli.VisualStimulus{
		stimuli.NewTextBox("Exemples", 800, control.Point(0, 320), control.White),
		stimuli.NewPictureFromMemory(pngContinu, -dx, y),
		stimuli.NewPictureFromMemory(pngDiscontinu, dx, y),
		stimuli.NewTextBox(fmt.Sprintf("CONTINUE (touche %s)\nune seule forme", contName), 440, control.Point(-dx, -190), control.White),
		stimuli.NewTextBox(fmt.Sprintf("DISCONTINUE (touche %s)\ndeux formes distinctes", discName), 440, control.Point(dx, -190), control.White),
		stimuli.NewTextBox("Appuyez sur ESPACE pour continuer.", 800, control.Point(0, -300), control.White),
	}
	if err := stimuli.PreloadAllVisual(exp.Screen, stims); err != nil {
		return err
	}
	defer func() {
		for _, s := range stims {
			_ = s.Unload()
		}
	}()

	// Même séquence que exp.Show (effacer, dessiner, afficher), avec plusieurs
	// stimuli sur le même écran.
	if err := exp.Screen.Clear(); err != nil {
		return err
	}
	for _, s := range stims {
		if err := s.Draw(exp.Screen); err != nil {
			return err
		}
	}
	if _, err := exp.Screen.FlipTS(); err != nil {
		return err
	}
	return exp.Keyboard.WaitKey(control.K_SPACE)
}

// ── Programme principal ──────────────────────────────────────────────────────

func main() {
	exp := control.NewExperimentFromFlags(expName, control.RGB(bgGray, bgGray, bgGray), control.White, 26)
	defer exp.End()

	if err := exp.SetLogicalSize(logicalW, logicalH); err != nil {
		exp.Fatal("taille logique : %v", err)
	}
	if *stimMSArg < 1 || *repsArg < 1 {
		exp.Fatal("-stim et -reps doivent être positifs (reçu %d et %d)", *stimMSArg, *repsArg)
	}

	// Graine de session : notée dans le fichier d'information.
	sessionSeed := rand.Uint64() >> 11
	rng := rand.New(rand.NewPCG(sessionSeed, 0x51A7E))

	// Correspondance touches/réponses, fixe pour tous les participants :
	// F (main gauche) = continue, J (main droite) = discontinue, dans le même
	// ordre gauche/droite que sur les écrans de consigne et de réponse.
	contKey, discKey := control.K_F, control.K_J
	contName, discName := contKey.KeyName(), discKey.KeyName()
	mapping := fmt.Sprintf("%s=continue;%s=discontinue", contName, discName)
	respKeys := []control.Keycode{contKey, discKey}

	practice := buildTrials("entrainement", 2, rng) // 8 essais
	mainTrials := buildTrials("test", *repsArg, rng)

	exp.AddDataVariableNames([]string{
		"phase", "essai", "bords", "surface",
		"surface_gauche", "surface_droite", "decalage_px", "graine_forme",
		"touche", "reponse", "tr_ms",
		"images_flash", "duree_flash_ms", "duree_masque_ms", "duree_image_ms",
		"correspondance", "age", "vision",
	})

	// Comptes des réponses « continue » par condition (résumé de fin).
	type tally struct{ n, cont int }
	stats := map[condition]*tally{}
	for _, c := range conditions {
		stats[c] = &tally{}
	}

	completed := false
	err := exp.Run(func() error {
		// Durée réelle d'une image, puis nombre d'images du flash et du masque.
		frameDur, err := measureFrameDuration(exp)
		if err != nil {
			return err
		}
		stimFrames := framesFor(*stimMSArg, frameDur)
		maskFrames := framesFor(maskMS, frameDur)
		frameMS := float64(frameDur) / 1e6

		exp.Data.WriteComment("--PARAMETRES DE SESSION")
		for _, line := range []string{
			fmt.Sprintf("graine_session: %d", sessionSeed),
			fmt.Sprintf("correspondance_touches: %s", mapping),
			fmt.Sprintf("age: %s ; vision: %s", *ageArg, *visionArg),
			fmt.Sprintf("duree_image_nominale_ms: %.3f", float64(exp.Screen.FrameDuration())/1e6),
			fmt.Sprintf("duree_image_mesuree_ms: %.3f (mediane de %d images)", frameMS, frameSamples),
			fmt.Sprintf("flash: %d ms demandees -> %d images (%.1f ms)", *stimMSArg, stimFrames, float64(stimFrames)*frameMS),
			fmt.Sprintf("masque: %d ms demandees -> %d images (%.1f ms)", maskMS, maskFrames, float64(maskFrames)*frameMS),
			fmt.Sprintf("fixation_ms: %d-%d ; intervalle_inter_essais_ms: %d", fixMinMS, fixMaxMS, itiMS),
			fmt.Sprintf("essais: %d entrainement + %d test (%d repetitions x %d conditions)",
				len(practice), len(mainTrials), *repsArg, len(conditions)),
			fmt.Sprintf("image: %dx%d px ; occulteur: %dx%d px ; espace logique %dx%d",
				imgW, imgH, occluderW, occluderH, logicalW, logicalH),
			fmt.Sprintf("decalage_non_relatables_px: %d-%d", minShift, maxShift),
			fmt.Sprintf("gris: fond %d, textures %.0f/%.0f", bgGray, texDark, texLight),
		} {
			exp.Data.WriteComment(line)
		}
		fmt.Printf("Image : %.2f ms (%.1f Hz) ; flash : %d images ; masque : %d images\n",
			frameMS, 1000/frameMS, stimFrames, maskFrames)

		fixation := stimuli.NewFixCross(fixSize, fixLineWidth, control.White)
		prompt := stimuli.NewTextBox(fmt.Sprintf(promptText, contName, discName), 800, control.Point(0, 0), control.White)
		if err := stimuli.PreloadAllVisual(exp.Screen, []stimuli.VisualStimulus{fixation, prompt}); err != nil {
			return err
		}
		defer prompt.Unload()

		trialNum := 0

		// runTrial présente un essai et enregistre une ligne de données.
		runTrial := func(t trial) error {
			// Écran vide pendant l'intervalle inter-essais, mis à profit pour
			// dessiner la figure et le masque de l'essai.
			if err := exp.Blank(0); err != nil {
				return err
			}
			prepStart := time.Now()
			fig := newFigure(t.seed, t.edges == "relatables")
			stimPNG, err := encodePNG(renderFigure(fig, t.left, t.right))
			if err != nil {
				return fmt.Errorf("image de la figure : %w", err)
			}
			maskPNG, err := encodePNG(renderMask(rng))
			if err != nil {
				return fmt.Errorf("image du masque : %w", err)
			}
			stim := stimuli.NewPictureFromMemory(stimPNG, 0, 0)
			mask := stimuli.NewPictureFromMemory(maskPNG, 0, 0)
			if err := stimuli.PreloadAllVisual(exp.Screen, []stimuli.VisualStimulus{stim, mask}); err != nil {
				return err
			}
			defer stim.Unload()
			defer mask.Unload()
			if rest := itiMS - int(time.Since(prepStart).Milliseconds()); rest > 0 {
				if err := exp.Wait(rest); err != nil {
					return err
				}
			}

			// Croix de fixation, de durée variable pour éviter l'anticipation.
			// Elle est comptée en images (ShowFrames) et non attendue avec un
			// minuteur (ShowTimed) : le flash commence ainsi sur une image,
			// comme le masque. Après une attente au minuteur, dans le
			// navigateur, le début du flash était horodaté n'importe où dans
			// l'image en cours (duree_flash_ms entre 135 et 150 ms au lieu de
			// 150), et sa première image se confondait probablement avec la
			// deuxième (8 images affichées au lieu de 9).
			fixFrames := framesFor(fixMinMS+rng.IntN(fixMaxMS-fixMinMS+1), frameDur)
			if _, err := exp.ShowFrames(fixation, fixFrames); err != nil {
				return err
			}

			// Flash, masque dès l'image suivante, puis question. Rien n'alloue
			// de mémoire dans cette séquence : le ramasse-miettes est suspendu.
			clearKeys(exp)
			old := debug.SetGCPercent(-1)
			onset, err := exp.ShowFrames(stim, stimFrames)
			var maskOnset, promptOnset uint64
			if err == nil {
				maskOnset, err = exp.ShowFrames(mask, maskFrames)
			}
			if err == nil {
				promptOnset, err = exp.ShowTS(prompt)
			}
			debug.SetGCPercent(old)
			if err != nil {
				return err
			}

			// Une touche pressée pendant le flash ou le masque compte aussi :
			// GetKeyEventTS la renvoie avec son horodatage d'origine. Une
			// touche antérieure au flash qui aurait échappé à clearKeys est
			// ignorée.
			var key control.Keycode
			var keyTS uint64
			for {
				key, keyTS, err = exp.Keyboard.GetKeyEventTS(respKeys, -1)
				if err != nil {
					return err // Échap ou fermeture : l'essai en cours n'est pas noté
				}
				if keyTS >= onset {
					break
				}
			}
			response := "continue"
			if key == discKey {
				response = "discontinue"
			}
			rt := (int64(keyTS) - int64(onset)) / 1_000_000 // depuis le début du flash

			trialNum++
			exp.Data.Add(t.phase, trialNum, t.edges, t.surface,
				t.left.String(), t.right.String(), int(math.Round(fig.shift)), t.seed,
				key.KeyName(), response, rt,
				stimFrames, ms(maskOnset-onset), ms(promptOnset-maskOnset), math.Round(frameMS*1000)/1000,
				mapping, *ageArg, *visionArg)
			fmt.Printf("%-12s %3d  %-14s %-10s %-7s/%-7s  flash=%.1f ms  %-11s tr=%d ms\n",
				t.phase, trialNum, t.edges, t.surface, t.left, t.right,
				ms(maskOnset-onset), response, rt)

			if t.phase == "test" {
				stats[t.condition].n++
				if response == "continue" {
					stats[t.condition].cont++
				}
			}
			return nil
		}

		// ── Consignes et entraînement ──
		if err := exp.ShowInstructions(instructions1); err != nil {
			return err
		}
		if err := showExemples(exp, contName, discName); err != nil {
			return err
		}
		if err := exp.ShowInstructions(fmt.Sprintf(instructions2, contName, discName, len(practice))); err != nil {
			return err
		}
		for _, t := range practice {
			if err := runTrial(t); err != nil {
				return err
			}
		}

		// ── Bloc principal, avec une pause au milieu ──
		if err := exp.ShowInstructions(fmt.Sprintf(instructionsMain, len(mainTrials), contName, discName)); err != nil {
			return err
		}
		half := len(mainTrials) / 2
		for i, t := range mainTrials {
			if i == half && half > 0 {
				if err := exp.ShowInstructions(fmt.Sprintf(pauseText, i, len(mainTrials), contName, discName)); err != nil {
					return err
				}
			}
			if err := runTrial(t); err != nil {
				return err
			}
		}
		completed = true
		return control.EndLoop
	})
	if err != nil && !control.IsEndLoop(err) {
		exp.Fatal("erreur pendant l'expérience : %v", err)
	}

	// Résumé : proportion de réponses « continue » par condition.
	exp.Data.WriteComment("--RESUME (bloc test)")
	exp.Data.WriteComment(fmt.Sprintf("session_complete: %t", completed))
	for _, c := range conditions {
		s := stats[c]
		line := fmt.Sprintf("continue %-14s %-10s : %d/%d", c.edges, c.surface, s.cont, s.n)
		exp.Data.WriteComment(line)
		fmt.Println(line)
	}

	// Navigateur : envoi des données au serveur (voir upload_js.go). Sur
	// ordinateur, goxpyriment les enregistre dans ~/goxpy_data à exp.End().
	uploadResults(exp, completed)
}
