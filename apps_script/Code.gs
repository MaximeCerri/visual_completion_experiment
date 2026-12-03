/**
 * Réception des données de l'expérience « completion-visuelle ».
 *
 * La page de l'expérience (web/index.html) envoie, à la fin de chaque session,
 * une requête POST dont le corps est du JSON :
 *   { v, jeton, session, complet, csv, info }
 * Le script enregistre deux fichiers dans le dossier DOSSIER de votre Google
 * Drive :
 *   <session>_<date>.csv        une ligne par essai (fichier de goxpyriment)
 *   <session>_<date>-info.txt   paramètres de la session
 * (suffixe « _incomplet » si le participant a arrêté avant la fin).
 *
 * Le script ne fait qu'écrire : il ne renvoie jamais de données.
 *
 * Déploiement (voir README.md) : Déployer > Nouveau déploiement > Application
 * Web ; Exécuter en tant que : Moi ; Qui peut accéder : Tout le monde.
 */

const DOSSIER = "completion-visuelle-donnees";
// Jeton facultatif. S'il n'est pas vide, il doit être identique à JETON dans
// web/index.html. Il est visible dans le code de la page : il n'écarte que
// les envois au hasard, pas un tiers déterminé.
const JETON = "";
const TAILLE_MAX = 500000; // octets ; une session complète en fait environ 25 000

function doPost(e) {
  try {
    const texte = e && e.postData ? e.postData.contents : "";
    if (!texte || texte.length > TAILLE_MAX) {
      return reponse_({ ok: false, erreur: "taille" });
    }
    const donnees = JSON.parse(texte);
    if (JETON && donnees.jeton !== JETON) {
      return reponse_({ ok: false, erreur: "jeton" });
    }
    const session = String(donnees.session || "").replace(/[^A-Za-z0-9]/g, "").slice(0, 32);
    if (!session || typeof donnees.csv !== "string") {
      return reponse_({ ok: false, erreur: "format" });
    }

    const date = Utilities.formatDate(new Date(), "Europe/Paris", "yyyyMMdd-HHmmss");
    const nom = session + "_" + date + (donnees.complet ? "" : "_incomplet");
    const dossier = dossier_();
    dossier.createFile(nom + ".csv", donnees.csv, MimeType.CSV);
    if (typeof donnees.info === "string" && donnees.info) {
      dossier.createFile(nom + "-info.txt", donnees.info, MimeType.PLAIN_TEXT);
    }
    return reponse_({ ok: true });
  } catch (err) {
    console.error(err);
    return reponse_({ ok: false, erreur: "serveur" });
  }
}

// Ouvrir l'adresse du script dans un navigateur permet de vérifier qu'il est
// bien déployé.
function doGet() {
  return reponse_({ ok: true, message: "Le script de réception fonctionne." });
}

function dossier_() {
  const existants = DriveApp.getFoldersByName(DOSSIER);
  return existants.hasNext() ? existants.next() : DriveApp.createFolder(DOSSIER);
}

function reponse_(objet) {
  return ContentService.createTextOutput(JSON.stringify(objet))
    .setMimeType(ContentService.MimeType.JSON);
}
