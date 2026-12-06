package main

import (
	"fmt"
	"image/png"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

// Chaque graine doit donner une figure valide dans les deux conditions de
// bords, sans recourir à la figure de secours.
func TestFigures(t *testing.T) {
	for seed := uint64(0); seed < 3000; seed++ {
		for _, rel := range []bool{true, false} {
			f := newFigure(seed, rel)
			if f.fallback {
				t.Fatalf("graine %d (relatable=%v) : aucun tirage valide", seed, rel)
			}
			for _, frag := range [][]pt{f.left, f.right} {
				if !inBounds(frag) || !isSimple(frag) || minAngle(frag) < minAngleDeg {
					t.Fatalf("graine %d (relatable=%v) : fragment invalide %v", seed, rel, frag)
				}
			}
			s := math.Abs(f.shift)
			if rel && f.shift != 0 || !rel && (s < minShift || s > maxShift || s != math.Round(s)) {
				t.Fatalf("graine %d (relatable=%v) : décalage %.1f inattendu", seed, rel, f.shift)
			}
		}
	}
}

// Les deux versions d'une même graine sont les mêmes fragments, seulement
// décalés verticalement.
func TestSameShapeBothConditions(t *testing.T) {
	for seed := uint64(0); seed < 200; seed++ {
		a, b := newFigure(seed, true), newFigure(seed, false)
		for i := range a.left {
			if a.left[i].x != b.left[i].x || math.Abs((a.left[i].y-b.left[i].y)-b.shift/2) > 1e-9 {
				t.Fatalf("graine %d : le fragment gauche diffère entre les conditions", seed)
			}
		}
	}
}

// Les deux textures ont la même luminance moyenne : seule la texture change.
func TestTextureMeanLuminance(t *testing.T) {
	mean := func(s surface) float64 {
		var sum float64
		n := 0
		for y := 100; y < 340; y++ {
			for x := 100; x < 340; x++ {
				sum += grayAt(s, x, y)
				n++
			}
		}
		return sum / float64(n)
	}
	stripes, dots := mean(surfRayures), mean(surfPoints)
	if math.Abs(stripes-dots) > 2 {
		t.Fatalf("luminance moyenne : rayures %.1f, points %.1f", stripes, dots)
	}
	t.Logf("luminance moyenne : rayures %.1f, points %.1f", stripes, dots)
}

// Le plan par défaut (24 répétitions des 4 conditions) donne 96 essais, avec
// les textures attendues, équilibrées entre variantes.
func TestDesign(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	ts := buildTrials("test", 24, rng)
	if len(conditions) != 4 || len(ts) != 96 {
		t.Fatalf("%d conditions et %d essais au lieu de 4 et 96", len(conditions), len(ts))
	}
	count := map[condition]int{}
	variants := map[string]int{}
	for _, tr := range ts {
		count[tr.condition]++
		same := tr.left == tr.right
		if same != (tr.surface == "identique") {
			t.Fatalf("surfaces %v/%v incohérentes avec %q", tr.left, tr.right, tr.surface)
		}
		variants[fmt.Sprint(tr.condition, tr.left)]++
		if tr.seed >= 1<<53 {
			t.Fatalf("graine %d trop grande", tr.seed)
		}
	}
	for _, c := range conditions {
		if count[c] != 24 {
			t.Fatalf("condition %v : %d essais au lieu de 24", c, count[c])
		}
	}
	if len(variants) != 8 {
		t.Fatalf("%d variantes au lieu de 8", len(variants))
	}
	for k, n := range variants {
		if n != 12 {
			t.Fatalf("variante %s : %d essais au lieu de 12", k, n)
		}
	}
}

// Avec HSS_APERCU=dossier, écrit des exemples de figures (2 par condition) et
// un masque, pour vérifier les stimuli à l'œil :
//
//	HSS_APERCU=apercu go test -run TestApercu
func TestApercu(t *testing.T) {
	dir := os.Getenv("HSS_APERCU")
	if dir == "" {
		t.Skip("définir HSS_APERCU=dossier pour écrire les images")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name string, f func(*os.File) error) {
		out, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer out.Close()
		if err := f(out); err != nil {
			t.Fatal(err)
		}
	}
	for i, c := range conditions {
		for v := 0; v < 2; v++ {
			l, r := surfacesFor(c, v)
			seed := uint64(100*i + v)
			img := renderFigure(newFigure(seed, c.edges == "relatables"), l, r)
			name := fmt.Sprintf("%s_%s_%d.png", c.edges, c.surface, v)
			write(name, func(o *os.File) error { return png.Encode(o, img) })
		}
	}
	mask := renderMask(rand.New(rand.NewPCG(7, 7)))
	write("masque.png", func(o *os.File) error { return png.Encode(o, mask) })
	continu, discontinu := renderExemples()
	write("exemple_continu.png", func(o *os.File) error { return png.Encode(o, continu) })
	write("exemple_discontinu.png", func(o *os.File) error { return png.Encode(o, discontinu) })
}

// Les deux exemples de l'écran d'introduction viennent de la même paire de
// fragments : seul le décalage vertical diffère.
func TestExemples(t *testing.T) {
	a, b := newFigure(exempleSeed, true), newFigure(exempleSeed, false)
	if a.fallback || b.fallback || a.shift != 0 || b.shift == 0 {
		t.Fatalf("graine d'exemple %d : continu %+v, discontinu %+v", exempleSeed, a.shift, b.shift)
	}
	c, d := renderExemples()
	if c.Bounds() != d.Bounds() || c.Bounds().Dx() == 0 || c.Bounds().Dy() == 0 {
		t.Fatalf("tailles des exemples : %v et %v", c.Bounds(), d.Bounds())
	}
}

// Durée de fabrication d'un essai (figure + masque + PNG) : elle doit tenir
// dans l'intervalle inter-essais.
func BenchmarkTrialImages(b *testing.B) {
	rng := rand.New(rand.NewPCG(3, 4))
	for i := 0; i < b.N; i++ {
		if _, err := encodePNG(renderFigure(newFigure(uint64(i), i%2 == 0), surfRayures, surfPoints)); err != nil {
			b.Fatal(err)
		}
		if _, err := encodePNG(renderMask(rng)); err != nil {
			b.Fatal(err)
		}
	}
}
