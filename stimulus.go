// Fabrication des images : figures (deux fragments + occulteur) et masques.
//
// Les images sont dessinées pixel par pixel en mémoire (image.RGBA), puis
// encodées en PNG et affichées avec stimuli.NewPictureFromMemory. On ne passe
// pas par stimuli.NewShape parce qu'il ne remplit que des polygones convexes et
// d'une seule couleur, alors qu'il faut ici des fragments non convexes (encoche)
// et remplis de textures (rayures, points).
package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/rand/v2"
	"sort"
)

// ── Géométrie (pixels logiques d'un écran de 1024×768) ───────────────────────

const (
	imgW = 760 // largeur de l'image du stimulus et du masque
	imgH = 460 // hauteur

	occluderW = 110 // largeur de l'occulteur (rectangle bleu, au centre)
	occluderH = 400 // hauteur de l'occulteur

	margin       = 10 // marge minimale entre un fragment et le bord de l'image
	minThickness = 35 // épaisseur minimale d'un fragment au niveau du coude

	minShift, maxShift = 10, 50 // décalage vertical des bords non relatables (px)
)

// Couleurs. Le fond de l'image doit être exactement celui de l'expérience
// (bgGray dans main.go), sinon le bord de l'image se verrait.
var (
	bgRGB       = color.RGBA{bgGray, bgGray, bgGray, 255}
	occluderRGB = color.RGBA{60, 90, 150, 255}
)

// Niveaux de gris des surfaces.
const (
	// Les deux textures alternent les mêmes deux gris, moitié-moitié : leur
	// luminance moyenne est la même (≈ 150), seule la texture diffère.
	texLight = 205.0
	texDark  = 95.0

	stripePeriod = 10.0 // période des rayures obliques (px)
	dotPeriod    = 12.0 // pas de la grille de points (px)
	dotRadius    = 4.8  // π·r²/p² ≈ 0,50 : même proportion de clair que les rayures
)

// surface est la texture d'un fragment.
type surface int

const (
	surfRayures surface = iota // rayures obliques
	surfPoints                 // points
)

func (s surface) String() string {
	return [...]string{"rayures", "points"}[s]
}

// ── Figures ──────────────────────────────────────────────────────────────────

// pt est un point en coordonnées « scène » : origine au centre de l'image,
// x vers la droite, y vers le haut (comme goxpyriment).
type pt struct{ x, y float64 }

// figure : deux fragments visibles de part et d'autre de l'occulteur.
type figure struct {
	left, right []pt
	// shift est le décalage vertical (px) du fragment droit par rapport au
	// fragment gauche ; 0 quand les bords sont relatables.
	shift float64
	// fallback signale qu'aucun tirage valide n'a été trouvé (ne devrait
	// jamais arriver ; voir TestFigures).
	fallback bool
}

// newFigure tire une figure à partir d'une graine.
//
// Une même graine donne toujours la même paire de fragments. relatable choisit
// seulement leur alignement :
//
//   - relatable : au ras de l'occulteur, le bord haut du fragment gauche et
//     celui du fragment droit sont sur une même droite (de même pour le bord
//     bas). Les bords sont colinéaires, donc relatables au sens de Kellman et
//     Shipley (1991) ;
//   - non relatable : les mêmes fragments, décalés verticalement l'un par
//     rapport à l'autre de 10 à 50 px (minShift, maxShift). Les bords restent
//     parallèles mais ne sont plus alignés : leurs prolongements ne se
//     rejoignent pas, ils ne sont pas relatables.
//
// Le tirage n'est accepté que si les deux versions sont valides : la
// distribution des formes est donc identique dans les deux conditions, et la
// graine notée dans les données suffit à redessiner la figure vue.
func newFigure(seed uint64, relatable bool) figure {
	r := rand.New(rand.NewPCG(seed, seed^0x9E3779B97F4A7C15))
	for attempt := 0; attempt < 500; attempt++ {
		c0 := (r.Float64()*2 - 1) * 25 // hauteur du centre de la forme
		h0 := 80 + r.Float64()*50      // épaisseur derrière l'occulteur
		sT := (r.Float64()*2 - 1) * 0.3
		sB := (r.Float64()*2 - 1) * 0.3
		left, okL := newFragment(r, -1, c0, h0, sT, sB)
		right, okR := newFragment(r, +1, c0, h0, sT, sB)
		// Décalage de minShift à maxShift px, en pixels entiers (decalage_px,
		// dans les données, est donc exactement le décalage dessiné), vers le
		// haut ou vers le bas. Il reste inférieur à l'épaisseur de la forme au
		// ras de l'occulteur (au moins 13 px d'écart sur les 3000 graines de
		// TestFigures) : le bord haut d'un fragment n'est jamais aligné par
		// accident avec le bord bas de l'autre.
		shift := float64(minShift + r.IntN(maxShift-minShift+1))
		if r.IntN(2) == 0 {
			shift = -shift
		}
		if !okL || !okR {
			continue
		}
		leftShifted, rightShifted := translate(left, -shift/2), translate(right, shift/2)
		if !inBounds(left) || !inBounds(right) || !inBounds(leftShifted) || !inBounds(rightShifted) {
			continue
		}
		if relatable {
			return figure{left: left, right: right}
		}
		return figure{left: leftShifted, right: rightShifted, shift: shift}
	}
	return fallbackFigure(relatable)
}

// newFragment construit le fragment qui sort de l'occulteur du côté side
// (-1 = gauche, +1 = droite).
//
// Au ras de l'occulteur, ses bords suivent les droites y = c0 + h0/2 + sT·x
// (bord haut) et y = c0 - h0/2 + sB·x (bord bas), communes aux deux côtés.
// Plus loin, chaque bord fait un coude au hasard, et l'extrémité est coupée
// droit (ou en biais), en pointe, ou avec une encoche. Le fragment commence
// sous l'occulteur, qui le recouvre au dessin : les jonctions en T avec le
// bord de l'occulteur signalent l'occultation.
func newFragment(r *rand.Rand, side, c0, h0, sT, sB float64) ([]pt, bool) {
	yT := func(x float64) float64 { return c0 + h0/2 + sT*x }
	yB := func(x float64) float64 { return c0 - h0/2 + sB*x }

	xIn := side * occluderW / 4        // début, caché sous l'occulteur
	a1 := 35 + r.Float64()*45          // longueur visible avant le coude
	x1 := side * (occluderW/2 + a1)    // abscisse du coude (haut et bas)
	lenT := 40 + r.Float64()*90        // longueur après le coude, bord haut
	lenB := 40 + r.Float64()*90        // longueur après le coude, bord bas
	bendT := (r.Float64()*2 - 1) * 0.7 // pente après le coude, bord haut
	bendB := (r.Float64()*2 - 1) * 0.7 // pente après le coude, bord bas

	t1 := pt{x1, yT(x1)}
	b1 := pt{x1, yB(x1)}
	tEnd := pt{x1 + side*lenT, t1.y + bendT*lenT}
	bEnd := pt{x1 + side*lenB, b1.y + bendB*lenB}

	poly := []pt{{xIn, yT(xIn)}, t1, tEnd}
	mid := (tEnd.y + bEnd.y) / 2
	switch r.IntN(3) {
	case 0: // extrémité coupée droit ou en biais : rien à ajouter
	case 1: // pointe vers l'extérieur
		far := math.Max(math.Abs(tEnd.x), math.Abs(bEnd.x)) + 20 + r.Float64()*35
		poly = append(poly, pt{side * far, mid})
	case 2: // encoche vers l'intérieur
		near := math.Min(math.Abs(tEnd.x), math.Abs(bEnd.x)) - (12 + r.Float64()*25)
		if near < math.Abs(x1)+10 {
			return nil, false
		}
		poly = append(poly, pt{side * near, mid})
	}
	poly = append(poly, bEnd, b1, pt{xIn, yB(xIn)})

	// Épaisseur suffisante au bord de l'occulteur, au coude et à l'extrémité.
	xb := side * occluderW / 2
	if yT(xb)-yB(xb) < 50 || t1.y-b1.y < minThickness {
		return nil, false
	}
	xe := math.Min(lenT, lenB) // distance après le coude où finit le bord le plus court
	if (t1.y+bendT*xe)-(b1.y+bendB*xe) < 20 {
		return nil, false
	}
	return poly, isSimple(poly) && minAngle(poly) >= minAngleDeg
}

// minAngleDeg : angle minimal à chaque sommet. Plus aigu, un sommet devient
// une pointe de quelques pixels qui ressemble à un défaut d'affichage.
const minAngleDeg = 25

// minAngle renvoie le plus petit angle (en degrés) entre les deux côtés qui
// se rejoignent à un sommet du polygone.
func minAngle(poly []pt) float64 {
	n := len(poly)
	smallest := 180.0
	for i := range poly {
		p, a, b := poly[i], poly[(i+n-1)%n], poly[(i+1)%n]
		u, v := pt{a.x - p.x, a.y - p.y}, pt{b.x - p.x, b.y - p.y}
		cos := (u.x*v.x + u.y*v.y) / (math.Hypot(u.x, u.y) * math.Hypot(v.x, v.y))
		smallest = math.Min(smallest, math.Acos(math.Max(-1, math.Min(1, cos)))*180/math.Pi)
	}
	return smallest
}

// fallbackFigure : une barre droite, utilisée seulement si aucun tirage n'est
// valide.
func fallbackFigure(relatable bool) figure {
	bar := func(side float64) []pt {
		x0, x1 := side*occluderW/4, side*(occluderW/2+150)
		return []pt{{x0, 50}, {x1, 50}, {x1, -50}, {x0, -50}}
	}
	f := figure{left: bar(-1), right: bar(1), fallback: true}
	if !relatable {
		f.shift = (minShift + maxShift) / 2
		f.left, f.right = translate(f.left, -f.shift/2), translate(f.right, f.shift/2)
	}
	return f
}

func translate(poly []pt, dy float64) []pt {
	out := make([]pt, len(poly))
	for i, p := range poly {
		out[i] = pt{p.x, p.y + dy}
	}
	return out
}

func inBounds(poly []pt) bool {
	for _, p := range poly {
		if math.Abs(p.x) > imgW/2-margin || math.Abs(p.y) > imgH/2-margin {
			return false
		}
	}
	return true
}

// cross est le produit vectoriel (b-a)×(c-a).
func cross(a, b, c pt) float64 {
	return (b.x-a.x)*(c.y-a.y) - (b.y-a.y)*(c.x-a.x)
}

// isSimple vérifie qu'aucun côté du polygone n'en coupe un autre non adjacent.
func isSimple(poly []pt) bool {
	n := len(poly)
	for i := 0; i < n; i++ {
		a1, a2 := poly[i], poly[(i+1)%n]
		for j := i + 2; j < n; j++ {
			if i == 0 && j == n-1 {
				continue // côtés adjacents (le dernier rejoint le premier)
			}
			b1, b2 := poly[j], poly[(j+1)%n]
			if cross(b1, b2, a1)*cross(b1, b2, a2) < 0 && cross(a1, a2, b1)*cross(a1, a2, b2) < 0 {
				return false
			}
		}
	}
	return true
}

// ── Rendu ────────────────────────────────────────────────────────────────────

// renderFigure dessine les deux fragments, avec leurs surfaces, puis
// l'occulteur par-dessus.
func renderFigure(f figure, left, right surface) *image.RGBA {
	img := newImage()
	paintSurface(img, rasterize(f.left), left)
	paintSurface(img, rasterize(f.right), right)
	fillRect(img, (imgW-occluderW)/2, (imgH-occluderH)/2, occluderW, occluderH, occluderRGB)
	return img
}

// ── Exemples (écran d'introduction) ─────────────────────────────────────────

const (
	exempleSeed  = 3    // graine de la figure des exemples (sert aux deux versions)
	exempleHalfW = 340  // demi-largeur gardée autour de la figure (px de scène)
	exempleHalfH = 200  // demi-hauteur gardée (couvre l'occulteur)
	exempleScale = 0.68 // réduction pour tenir deux exemples côte à côte
)

// renderExemples renvoie les deux exemples de l'écran d'introduction : la
// même paire de fragments, bords alignés (continue) à gauche et décalés
// (discontinue) à droite, avec la même texture sur les deux fragments.
func renderExemples() (continu, discontinu *image.RGBA) {
	continu = renderExemple(newFigure(exempleSeed, true))
	discontinu = renderExemple(newFigure(exempleSeed, false))
	return continu, discontinu
}

// renderExemple dessine une figure avec son occulteur, recadrée autour de la
// figure puis réduite à exempleScale.
func renderExemple(f figure) *image.RGBA {
	full := renderFigure(f, surfRayures, surfRayures)
	x0 := imgW/2 - exempleHalfW // rasterize place la scène à x + imgW/2, y vers le bas
	y0 := imgH/2 - exempleHalfH
	return reduce(full, image.Rect(x0, y0, x0+2*exempleHalfW, y0+2*exempleHalfH), exempleScale)
}

// reduce réduit la zone r de src au facteur f, en moyennant chaque bloc de
// pixels source qui correspond à un pixel de sortie (filtre en boîte).
func reduce(src *image.RGBA, r image.Rectangle, f float64) *image.RGBA {
	w := int(math.Round(float64(r.Dx()) * f))
	h := int(math.Round(float64(r.Dy()) * f))
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		sy0 := r.Min.Y + int(math.Floor(float64(y)/f))
		sy1 := min(r.Min.Y+int(math.Ceil(float64(y+1)/f)), r.Max.Y)
		for x := 0; x < w; x++ {
			sx0 := r.Min.X + int(math.Floor(float64(x)/f))
			sx1 := min(r.Min.X+int(math.Ceil(float64(x+1)/f)), r.Max.X)
			var sum [3]int
			n := 0
			for sy := sy0; sy < sy1; sy++ {
				for sx := sx0; sx < sx1; sx++ {
					i := src.PixOffset(sx, sy)
					sum[0] += int(src.Pix[i+0])
					sum[1] += int(src.Pix[i+1])
					sum[2] += int(src.Pix[i+2])
					n++
				}
			}
			o := dst.PixOffset(x, y)
			dst.Pix[o+0] = uint8((sum[0] + n/2) / n)
			dst.Pix[o+1] = uint8((sum[1] + n/2) / n)
			dst.Pix[o+2] = uint8((sum[2] + n/2) / n)
			dst.Pix[o+3] = 255
		}
	}
	return dst
}

// renderMask dessine un masque de motifs (« pattern mask ») qui couvre toute
// la zone du stimulus : un damier de carrés de gris aléatoires, recouvert de
// polygones aléatoires texturés ou de la couleur de l'occulteur. Il contient
// les mêmes ingrédients que les figures (bords obliques, rayures, points), ce
// qui interrompt le traitement de la figure et empêche une persistance
// rétinienne.
func renderMask(r *rand.Rand) *image.RGBA {
	img := newImage()
	const cell = 20
	for y := 0; y < imgH; y += cell {
		for x := 0; x < imgW; x += cell {
			fillRect(img, x, y, cell, cell, grayRGB(40+r.Float64()*180))
		}
	}
	for k := 0; k < 70; k++ {
		cx := (r.Float64() - 0.5) * imgW
		cy := (r.Float64() - 0.5) * imgH
		radius := 20 + r.Float64()*60
		nv := 3 + r.IntN(3)
		phase := r.Float64() * 2 * math.Pi
		poly := make([]pt, nv)
		for i := range poly {
			a := phase + 2*math.Pi*float64(i)/float64(nv)
			rr := radius * (0.6 + 0.4*r.Float64())
			poly[i] = pt{cx + rr*math.Cos(a), cy + rr*math.Sin(a)}
		}
		cov := rasterize(poly)
		if r.IntN(6) == 0 {
			paint(cov, img, func(int, int) color.RGBA { return occluderRGB })
		} else {
			paintSurface(img, cov, surface(r.IntN(2)))
		}
	}
	return img
}

// grayAt est le niveau de gris d'une surface au pixel (px, py).
//
// Les textures sont ancrées sur l'image entière, pas sur le fragment : deux
// fragments de même texture sont donc en phase de part et d'autre de
// l'occulteur. Les bords des rayures et des points sont lissés sur environ un
// pixel (anticrénelage).
func grayAt(s surface, px, py int) float64 {
	x, y := float64(px)+0.5, float64(py)+0.5
	if s == surfRayures {
		half := stripePeriod / 2
		u := math.Mod((x+y)/math.Sqrt2, stripePeriod)
		var d float64 // distance signée au bord de rayure le plus proche (> 0 dans le clair)
		if u < half {
			d = math.Min(u, half-u)
		} else {
			d = -math.Min(u-half, stripePeriod-u)
		}
		return texDark + (texLight-texDark)*clamp01(0.5+d)
	}
	// surfPoints
	cx := (math.Floor(x/dotPeriod) + 0.5) * dotPeriod
	cy := (math.Floor(y/dotPeriod) + 0.5) * dotPeriod
	d := math.Hypot(x-cx, y-cy)
	return texDark + (texLight-texDark)*clamp01(dotRadius-d+0.5)
}

// coverage est la couverture (0..1) d'un polygone sur une zone rectangulaire
// de l'image (sa boîte englobante), en pixels.
type coverage struct {
	x0, y0, w, h int
	a            []float32
}

// rasterize calcule la couverture d'un polygone donné en coordonnées scène :
// 4 sous-lignes par ligne de pixels, couverture horizontale exacte
// (anticrénelage), règle pair-impair.
func rasterize(poly []pt) coverage {
	const sub = 4
	p := make([]pt, len(poly))
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for i, q := range poly {
		p[i] = pt{q.x + imgW/2, imgH/2 - q.y} // vers les pixels (y vers le bas)
		minX, maxX = math.Min(minX, p[i].x), math.Max(maxX, p[i].x)
		minY, maxY = math.Min(minY, p[i].y), math.Max(maxY, p[i].y)
	}
	x0 := clampInt(int(math.Floor(minX)), 0, imgW)
	x1 := clampInt(int(math.Ceil(maxX))+1, 0, imgW)
	y0 := clampInt(int(math.Floor(minY)), 0, imgH)
	y1 := clampInt(int(math.Ceil(maxY))+1, 0, imgH)
	c := coverage{x0: x0, y0: y0, w: x1 - x0, h: y1 - y0}
	if c.w <= 0 || c.h <= 0 {
		return coverage{}
	}
	c.a = make([]float32, c.w*c.h)
	xs := make([]float64, 0, len(p))
	for py := y0; py < y1; py++ {
		row := c.a[(py-y0)*c.w : (py-y0+1)*c.w]
		for s := 0; s < sub; s++ {
			y := float64(py) + (float64(s)+0.5)/sub
			xs = xs[:0]
			for i := range p {
				a, b := p[i], p[(i+1)%len(p)]
				if (a.y <= y) != (b.y <= y) {
					xs = append(xs, a.x+(y-a.y)*(b.x-a.x)/(b.y-a.y))
				}
			}
			sort.Float64s(xs)
			for k := 0; k+1 < len(xs); k += 2 {
				addSpan(row, xs[k]-float64(x0), xs[k+1]-float64(x0), 1.0/sub)
			}
		}
	}
	for i, v := range c.a {
		if v > 1 {
			c.a[i] = 1
		}
	}
	return c
}

// addSpan ajoute le poids w, au prorata de la longueur couverte, aux pixels
// de row couverts par l'intervalle [xa, xb).
func addSpan(row []float32, xa, xb float64, w float32) {
	xa, xb = math.Max(0, xa), math.Min(float64(len(row)), xb)
	if xb <= xa {
		return
	}
	ia, ib := int(xa), int(xb)
	if ia == ib {
		row[ia] += w * float32(xb-xa)
		return
	}
	row[ia] += w * float32(float64(ia+1)-xa)
	for i := ia + 1; i < ib; i++ {
		row[i] += w
	}
	if ib < len(row) {
		row[ib] += w * float32(xb-float64(ib))
	}
}

// paintSurface peint la surface s là où cov couvre l'image.
func paintSurface(img *image.RGBA, cov coverage, s surface) {
	paint(cov, img, func(px, py int) color.RGBA { return grayRGB(grayAt(s, px, py)) })
}

// paint mélange la couleur col(px, py) à l'image, pondérée par la couverture.
func paint(cov coverage, img *image.RGBA, col func(px, py int) color.RGBA) {
	for y := 0; y < cov.h; y++ {
		for x := 0; x < cov.w; x++ {
			a := cov.a[y*cov.w+x]
			if a <= 0 {
				continue
			}
			px, py := cov.x0+x, cov.y0+y
			c := col(px, py)
			i := img.PixOffset(px, py)
			img.Pix[i+0] = blend(img.Pix[i+0], c.R, a)
			img.Pix[i+1] = blend(img.Pix[i+1], c.G, a)
			img.Pix[i+2] = blend(img.Pix[i+2], c.B, a)
		}
	}
}

func newImage() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, imgW, imgH))
	fillRect(img, 0, 0, imgW, imgH, bgRGB)
	return img
}

func fillRect(img *image.RGBA, x, y, w, h int, c color.RGBA) {
	for py := y; py < y+h; py++ {
		for px := x; px < x+w; px++ {
			i := img.PixOffset(px, py)
			img.Pix[i+0], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, 255
		}
	}
}

func grayRGB(g float64) color.RGBA {
	v := uint8(math.Round(math.Max(0, math.Min(255, g))))
	return color.RGBA{v, v, v, 255}
}

func blend(dst, src uint8, a float32) uint8 {
	return uint8(float32(dst)*(1-a) + float32(src)*a + 0.5)
}

func clamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }

func clampInt(v, lo, hi int) int { return max(lo, min(hi, v)) }

// encodePNG encode l'image sans compression : c'est le plus rapide, et la
// taille n'a pas d'importance puisque l'image ne quitte pas la mémoire.
func encodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.NoCompression}
	if err := enc.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
