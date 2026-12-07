# Complétion visuelle : bords et surfaces

Expérience en ligne de perception visuelle, écrite avec
[goxpyriment](https://chrplr.github.io/goxpyriment) (Go, compilé en
WebAssembly pour le navigateur).

- Faire l'expérience : <https://maximecerri.github.io/visual_completion_experiment/>
- Code : <https://github.com/MaximeCerri/visual_completion_experiment>

## Sommaire

- [L'expérience](#lexpérience)
- [Résultats](#résultats)
  - [Participants et exclusions](#participants-et-exclusions)
  - [Pourcentage global de réussite](#pourcentage-global-de-réussite)
  - [Pourcentage de réussite selon les conditions](#pourcentage-de-réussite-selon-les-conditions)
  - [Analyse statistique](#analyse-statistique)
  - [Conclusion](#conclusion)

## L'expérience

Cette expérience part de l'article de Yin, Kellman et Shipley,
_Surface completion complements boundary interpolation in the visual
integration of partly occluded objects_ (Perception, 1997, 26, 1459-1479).
Les auteurs y montrent qu'en plus de l'interpolation des bords, un second
processus, la complétion de surface, relie les fragments de même couleur ou de
même texture d'un objet partiellement occulté. Dans
leur discussion, ils avancent que « _unity information from surface
completion may override unity information from edge interpolation_ »
(p. 1476) : l'information d'unité apportée par la surface pourrait l'emporter
sur celle apportée par l'interpolation des bords. Notre expérience teste cette hypothèse.

Deux fragments d'une forme dépassent de part et d'autre d'un rectangle bleu
(l'occulteur). La figure est flashée environ 150 ms, puis masquée par un motif
brouillé afin de limiter la persistance rétinienne. Le participant répond avec le clavier si il pense avoir vu que les deux fragments forment
**une forme continue** qui passe derrière le rectangle, ou **deux formes
distinctes**.

2 facteurs diférents sont modifiés au fil des figures : la texure de la surface et le décalage des bords. L'expérience cherche à déterminer l'influence de la texture sur la perception du décalage.

| Facteur   | Niveaux                                                                                                                                 |
| --------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| `bords`   | `relatables` : bords alignés de part et d'autre de l'occulteur ; `non_relatables` : mêmes fragments décalés verticalement de 10 à 50 px |
| `surface` | texture `identique` / `differente` entre les deux fragments (rayures / points, même luminance moyenne)                                  |

La forme des fragments change à chaque essai. Elle est tirée à partir d'une
graine (`graine_forme`), avec la même distribution dans les deux conditions de
bords.

![Un exemple de figure par condition](figures/stimuli.png)

_Un exemple de figure dans chacune des quatre conditions (avant le masque)._

Le test comporte 24 répétitions par condition (96 essais), précédé de
8 essais d'entraînement. Avant ceux-ci, un écran montre deux exemples, une figure continue à gauche et une discontinue à droite : c'est une image fixe, sans limite de temps.

Hypothèse : la similarité et la dissimilarité des caractéristiques de surface influencent l'intégration visuelle et en particulier l'interpolation des bords.

Nous nous attendons à obtenir, si l'hypothèse est vérifiée, des taux d'erreurs significativement inférieurs pour les cas où le rapport des surfaces coïncident avec le décalage des bords : si les bords sont alignés, moins d'erreurs lorsque les caractéristiques de surface sont identiques de part et d'autres du rectangle bleu et si les bords sont décalés, moins d'erreurs lorsque les caractéristiques de surface diffèrent.

## Résultats

### Participants et exclusions

19 participants (15 de 22 à 25 ans, 3 de 18 à 21 ans, 1 de 51 ans et plus ; vision normale pour 12,
corrigée pour 7). Les sessions ont eu lieu sur
l'ordinateur du participant, avec des écrans de 30 à 164 Hz.

- Les sessions arrêtées avant la fin de l'expérience ne sont pas pris en compte.
- Seuls les essais pendant la phase de test à proprement parlé sont gardés.
- Sur les 1 824 essais test, 12 sont exclus : 2 dont le flash s'écartait de
  plus de 20 ms des 150 ms prévus, et 10 avec un temps de réponse de plus
  de 5 s (participant sorti de la concentration du test par une distraction). Il reste **1 812 essais**. Aucune réponse n'est anticipée (< 150 ms).

### Pourcentage global de réussite

Un essai est considéré comme une réussite si le résultat indiqué par le participant (continue ou discontinue) coïncide avec le décalage des bords (respectivement aligné ou décalé avec un décalage >= 10 px). Nous pouvons donc calculer le pourcentage de réussite par session :

![Réponses correctes par session (désignée par leur identifiant anonymisé)](figures/pct_correct_par_session.png)

_Réponses correctes par session (désignée par leur identifiant anonymisé)_

Pour chaque session, un test binomial exact unilatéral (H0 : p = 0,5 ; H1 : p > 0,5)
compare le nombre de réponses correctes au hasard. Les sessions qui ne font pas
significativement mieux que le hasard (p ≥ 0.05) sont exclues de toutes
les analyses suivantes. La session P4HJSPW est donc exclue par ce test binomial.

### Pourcentage de réussite selon les conditions

Il est également intéressant d'étudier les résultats en fonction de la taille du décalage des bords. À quel moment un décalage est assez grand pour être perçu ?

![Réponses correctes selon l'amplitude du décalage](figures/pct_correct_decalage.png)

_Réponses correctes selon l'amplitude du décalage des bords (0 px = bords alignés). En gris, chaque valeur exacte de décalage (taille proportionnelle au nombre d'essais) ; en bleu, les moyennes par classe de 5 px sur les sessions, avec leur intervalle de confiance à 95 %._

Nous pouvons remarquer que les participants ne peuvent clairement identifier le décalage des bords lorqu'il est en dessous de 25 px environ : la figure apparaît comme unie.

Regardons maintenant le taux de réussite dans chacune des quatre conditions :

![Réponses correctes par condition](figures/pct_correct.png)

_Réponses correctes par condition (moyenne sur les 18 sessions retenues ± IC 95 %). Lignes : bords alignés / décalés ; colonnes : surface identique / différente._

Les bords alignés sont très bien reconnus (environ 92 %), les bords décalés
nettement moins (environ 69 %), ce qui rejoint l'observation précédente : une
partie des décalages (les plus faibles) n'est pas perçue. En revanche, la texture ne change
presque rien : 92,6 % contre 92,1 % pour les bords alignés, 69,1 % contre
68,6 % pour les bords décalés. Mais les grands décalages sont vus quelle que
soit la surface, ce qui peut masquer un effet de la texture. Si elle joue un
rôle, ce devrait être dans les cas ambigus, quand le décalage est trop petit
pour être vu clairement. Nous ne gardons donc, pour les bords décalés, que les
essais avec un décalage de 10 à 20 px :

![Réponses correctes, décalés limités à 10-20 px](figures/pct_correct_10-20px.png)

_Réponses correctes par condition, en ne gardant pour les bords décalés que les décalages de 10 à 20 px (tous les essais à bords alignés sont conservés). Moyenne sur les sessions ± IC 95 %._

Avec ces petits décalages, le taux de réussite tombe à environ 32 %, bien en
dessous du hasard : les participants voient le plus souvent une forme
continue alors que les bords sont décalés. La surface différente donne un
léger avantage (33,2 % contre 31,4 %), dans le sens prédit par l'hypothèse,
mais cet écart est très petit devant les intervalles de confiance (± 8 à 9
points) et repose sur une centaine d'essais par case. Même là où elle aurait
dû compter le plus, la différence de texture ne suffit donc pas à faire
percevoir la discontinuité des bords.

### Analyse statistique

Les tests portent sur les 18 sessions retenues (1 719 essais). Pour chaque
session, nous calculons la proportion de réponses « continue » dans chacune des
quatre conditions. Chaque participant compte ainsi une fois par condition, quel
que soit son nombre d'essais.

Dans cette mesure, l'hypothèse prédit un **effet principal de la surface** : plus
de réponses « continue » quand la texture est identique, que les bords soient
alignés ou décalés. C'est équivalent à l'interaction attendue sur le taux de
réussite. Une **interaction bords × surface** indiquerait en plus que l'effet de
la texture dépend de l'alignement des bords.

**ANOVA à mesures répétées 2 × 2** (bords × surface), sur la proportion de
« continue » :

| Effet           | F(1, 17) | p       | η² partiel |
| --------------- | -------- | ------- | ---------- |
| bords           | 226,0    | < 0,001 | 0,93       |
| surface         | 0,00     | 0,99    | 0,00       |
| bords × surface | 0,08     | 0,78    | 0,005      |

L'effet des bords est, comme attendu, très importnat : les participants répondent « continue » dans
92 % des essais à bords alignés, contre 31 % des essais à bords décalés. Il est
présent dans chacune des 18 sessions. La surface n'a pas d'effet significatif (p > 0.05), ni seule ni en
interaction avec les bords.

**Contrastes appariés** (t de Student, correction de Holm). L'effet des bords
est le même avec une surface identique (t(17) = 13,6, p < 0.001) et
avec une surface différente (t(17) = 14,6, p < 0.001). À l'inverse,
changer de texture déplace la proportion de « continue » de moins d'un point,
avec des bords alignés (t(17) = 0,21, p = 0,84) comme avec des bords décalés
(t(17) = −0,18, p = 0,86).

**Petits décalages seulement.** La même ANOVA, refaite en ne gardant pour les
bords décalés que les décalages de 10 à 20 px, ne montre toujours aucun effet de
texture de la surface (F(1, 17) = 0,13, p = 0,72, η² partiel = 0,008) ni d'interaction
(F(1, 17) = 0,04, p = 0,84).

### Conclusion

L'alignement des bords détermine presque à lui seul si les deux fragments sont
vus comme une même forme. L'effet dépend surtout de l'amplitude du décalage :
en dessous d'environ 25 px, les bords décalés sont le plus souvent vus comme
continus. Les participants se trompent plus souvent que le hasard.

La similarité de surface, elle, n'a aucun effet statistiquement significatif. Les participants ne
répondent pas plus souvent « continue » quand les textures sont identiques, que
les bords soient alignés ou décalés. C'est aussi vrai pour les petits décalages,
où la texture aurait pu départager une figure ambiguë.

Notre hypothèse n'est donc
pas vérifiée dans ces conditions : avec un flash de 150 ms suivi d'un masque,
l'interpolation des bords semble se faire sur la seule géométrie, sans que la
texture la facilite ou la freine.

Limites :

- 18 participants seulement.
- Une passation en ligne sur des écrans différents : la taille physique des
  stimuli, la distance à l'écran et la fréquence d'affichage n'étaient pas
  contrôlées.
- 24 essais par condition, et seulement quelques essais par participant pour
  les petits décalages, là où un effet de la texture était le plus attendu.
- Deux textures seulement (rayures et points), peut-être trop peu distinctes
  pour être traitées en 150 ms.
