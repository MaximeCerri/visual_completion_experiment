# Complétion visuelle : bords et surfaces

Expérience en ligne de perception visuelle, écrite avec
[goxpyriment](https://chrplr.github.io/goxpyriment) (Go, compilé en
WebAssembly pour le navigateur). Les participants ouvrent un lien, font
l'expérience (environ 5 minutes) et les données arrivent dans votre Google
Drive.

## L'expérience

Deux fragments d'une forme dépassent de part et d'autre d'un rectangle bleu
(l'occulteur). La figure est flashée environ 150 ms, puis masquée par un motif
brouillé. Le participant répond avec le clavier si les deux fragments forment
**une forme continue** qui passe derrière le rectangle, ou **deux formes
distinctes** (touche F, à gauche = continue ; touche J, à droite =
discontinue, identique pour tous les participants).

Plan intra-sujet 2 × 2, 24 répétitions par condition (96 essais), précédé de
8 essais d'entraînement. Avant ceux-ci, un écran montre deux exemples, une figure continue à gauche et une discontinue à droite : c'est une image fixe, sans limite de temps, qu'on passe avec ESPACE comme les consignes. Facteurs :

| Facteur   | Niveaux                                                                                                                                 |
| --------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| `bords`   | `relatables` : bords alignés de part et d'autre de l'occulteur ; `non_relatables` : mêmes fragments décalés verticalement de 10 à 50 px |
| `surface` | texture `identique` / `differente` entre les deux fragments (rayures / points, même luminance moyenne)                                  |
La forme des fragments change à chaque essai. Elle est tirée à partir d'une
graine (`graine_forme`), avec la même distribution dans les deux conditions de
bords. On peut donc redessiner la figure exacte d'un essai.

Cadre théorique : Kellman & Shipley (1991), _Cognitive Psychology_ 23 ;
Yin, Kellman & Shipley (1997), _Perception_ 26 ; Yin (1998), « A task-oriented
taxonomy of visual completion », _Behavioral and Brain Sciences_ 21(6).

## Fichiers

| Fichier                       | Rôle                                                                           |
| ----------------------------- | ------------------------------------------------------------------------------ |
| `main.go`                     | Déroulement : consignes, plan, essais, enregistrement des données              |
| `stimulus.go`                 | Fabrication des figures (fragments, occulteur, textures) et des masques        |
| `stimulus_test.go`            | Vérifications des stimuli et du plan ; images d'aperçu                         |
| `upload_js.go`                | Dans le navigateur : transmet les données à la page pour l'envoi               |
| `web/index.html`              | Page de lancement : informations, consentement, questions, écran de fin, envoi |
| `apps_script/Code.gs`         | Script Google qui reçoit les données et les range dans Google Drive            |
| `.github/workflows/pages.yml` | Construction et publication automatiques sur GitHub Pages                      |

## Tester sur son ordinateur

Il faut [Go](https://go.dev/dl/) 1.25 ou plus récent. Rien d'autre à installer :
SDL est inclus.

```bash
go run . -w -s 1 -reps 2     # fenêtre 1024×768, participant 1, version courte (8 + 8 essais)
go run . -w -s 1             # version complète
```

Les données sont écrites dans `~/goxpy_data/`. `Échap` arrête l'expérience.

Voir la version navigateur, avec la page de lancement :

```bash
go tool wasmsdl serve -html web/index.html .
```

puis ouvrir <http://localhost:8080/?reps=2>. Tant que l'adresse du script
Google n'est pas renseignée (voir plus bas), la page est en **mode test** : à
la fin, les données sont téléchargées dans un `.zip` au lieu d'être envoyées.

Vérifier les stimuli à l'œil (deux exemples par condition et un masque) :

```bash
HSS_APERCU=apercu go test -run TestApercu
```

## Les données

Un fichier CSV par session, une ligne par essai :

| Colonne                             | Contenu                                                                                                                   |
| ----------------------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| `subject_id`                        | Code de session anonyme (ex. `PK7Q2ZD`)                                                                                   |
| `phase`                             | `entrainement` ou `test`                                                                                                  |
| `essai`                             | Numéro d'ordre (entraînement compris)                                                                                     |
| `bords`, `surface`                  | Condition (voir le tableau du plan)                                                                                       |
| `surface_gauche`, `surface_droite`  | Texture du fragment : `rayures` ou `points`                                                                               |
| `decalage_px`                       | Décalage vertical (px) du fragment droit par rapport au gauche : 0 si relatables, sinon de ±10 à ±50 (sens tiré au hasard) |
| `graine_forme`                      | Graine de la forme : `newFigure(graine, relatable)` dans `stimulus.go` la redessine                                       |
| `touche`, `reponse`                 | Touche pressée et réponse : `continue` ou `discontinue`                                                                   |
| `tr_ms`                             | Temps de réponse depuis le début du flash (ms)                                                                            |
| `images_flash`, `duree_flash_ms`    | Durée du flash en images d'écran, et durée **mesurée**                                                                    |
| `duree_masque_ms`, `duree_image_ms` | Durée mesurée du masque ; durée d'une image d'écran                                                                       |
| `correspondance`                    | Attribution des touches pour ce participant                                                                               |
| `age`, `vision`                     | Réponses au questionnaire de la page de lancement                                                                         |

Le fichier `-info.txt` contient les paramètres de la session : fréquence de
l'écran mesurée, taille de la fenêtre, durées du flash et du masque, graine de
la session, durée de la session et résumé des réponses par condition.

Avant l'analyse, il est conseillé d'exclure :

- les essais `entrainement` ;
- les essais dont `duree_flash_ms` s'écarte nettement de 150 ms (ordinateur
  surchargé, onglet passé en arrière-plan) ;
- les réponses anticipées (`tr_ms` très court, par exemple < 150 ms) ;
- les sessions `_incomplet`, et éventuellement `vision` = `autre`.

## Remarques techniques

- **Durée du flash.** Le navigateur ne donne pas la fréquence de l'écran :
  goxpyriment suppose 60 Hz. L'expérience mesure donc la durée réelle d'une
  image au démarrage (médiane de 60 images), et convertit 150 ms en nombre
  d'images à partir de cette mesure : 9 images à 60 Hz, 18 à 120 Hz. La durée
  effective de chaque flash est enregistrée.
- **Taille.** L'expérience est dessinée dans un espace de 1024 × 768 pixels.
  Si la fenêtre est plus petite, l'ensemble est réduit sans déformation.
  La taille physique des stimuli varie donc d'un écran à l'autre.
- **Plein écran.** La page passe en plein écran au clic sur « Commencer
  l'expérience » (les navigateurs ne l'accordent qu'à la suite d'un clic) et en
  sort à l'écran de fin. Si le navigateur refuse, l'expérience se déroule dans
  la fenêtre. En plein écran, le navigateur garde `Échap` pour lui : une
  première pression quitte le plein écran, une seconde arrête l'expérience.
- **Touches pressées trop tôt.** `Keyboard.Clear()` de goxpyriment ne vide pas
  toujours la file d'événements de SDL3 : une touche pressée entre deux essais
  pouvait être prise pour la réponse de l'essai suivant (temps de réponse
  négatifs). `clearKeys` (dans `main.go`) le vide deux fois, et toute touche
  antérieure au flash est ignorée. Le détail est en commentaire dans le code.
- **Échec d'envoi.** La page fait 4 tentatives. Si toutes échouent, goxpyriment
  fait télécharger les données au participant dans un `.zip`, et la page lui
  demande de l'envoyer à `CONTACT`.
