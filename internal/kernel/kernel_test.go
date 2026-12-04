package kernel

import (
	"os"
	"path/filepath"
	"testing"
)

func TestChargerConfig(t *testing.T) {
	dir := t.TempDir()
	chemin := filepath.Join(dir, "conf.txt")
	contenu := "# commentaire\nport=9090\nnom=Test BDS\n\nduree_session_jours=7\n"
	if err := os.WriteFile(chemin, []byte(contenu), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := ChargerConfig(chemin)
	if err != nil {
		t.Fatalf("ChargerConfig: %v", err)
	}
	if cfg.Port != 9090 || cfg.Nom != "Test BDS" || cfg.DureeSessionJours != 7 {
		t.Errorf("config mal lue: %+v", cfg)
	}
	if cfg.Adresse() != "127.0.0.1:9090" {
		t.Errorf("Adresse() = %q, veut 127.0.0.1:9090", cfg.Adresse())
	}
	if cfg.CheminContenu != "contenu" {
		t.Errorf("valeur par défaut CheminContenu perdue: %q", cfg.CheminContenu)
	}
}

func TestChargerConfigHoteEtEnv(t *testing.T) {
	t.Setenv("GUMBEL_TEST_VAR", "/var/tmp/perso3")
	dir := t.TempDir()
	chemin := filepath.Join(dir, "conf.txt")
	contenu := "hote=0.0.0.0\nport=1443\nchemin_base=$GUMBEL_TEST_VAR/bds.db\n"
	if err := os.WriteFile(chemin, []byte(contenu), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := ChargerConfig(chemin)
	if err != nil {
		t.Fatalf("ChargerConfig: %v", err)
	}
	if cfg.Adresse() != "0.0.0.0:1443" {
		t.Errorf("Adresse() = %q, veut 0.0.0.0:1443 (Perso3 derriere Apache)", cfg.Adresse())
	}
	if cfg.CheminBase != "/var/tmp/perso3/bds.db" {
		t.Errorf("CheminBase = %q, expansion $VAR_HOME-like attendue", cfg.CheminBase)
	}
}

func TestChargerConfigInvalide(t *testing.T) {
	dir := t.TempDir()
	chemin := filepath.Join(dir, "conf.txt")
	if err := os.WriteFile(chemin, []byte("port=abc\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ChargerConfig(chemin); err == nil {
		t.Error("une erreur était attendue pour un port non numérique")
	}
}

func ecrireStockage(t *testing.T, fichiers map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for nom, contenu := range fichiers {
		if err := os.WriteFile(filepath.Join(dir, nom), []byte(contenu), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestStockageParseEtModeles(t *testing.T) {
	dir := ecrireStockage(t, map[string]string{
		"sports.txt": "[sport]\nslug: rugby\nnom: Rugby\n[/sport]\n[sport]\nslug: foot\nnom: Foot\n",
		"evenements.txt": "[evenement]\ntitre: TOSS\ninscription: ouverte\n" +
			"[evenement]\ntitre: Raid\ninscription: fermee\n",
		"scores.txt": "[resultats]\nactif: oui\n[score]\nsport: Rugby\nscore: 24 - 10\n",
	})
	stock := NouveauStockage(dir)
	if err := stock.Recharger(); err != nil {
		t.Fatalf("Recharger: %v", err)
	}
	if !stock.Pret() {
		t.Error("Pret() devrait être vrai après chargement")
	}
	sports := stock.Sports()
	if len(sports) != 2 || sports[0].Slug != "rugby" {
		t.Errorf("Sports() = %+v", sports)
	}
	if _, ok := stock.Sport("foot"); !ok {
		t.Error("Sport(foot) devrait exister")
	}
	if _, ok := stock.Sport("natation"); ok {
		t.Error("Sport(natation) ne devrait pas exister")
	}
	evs := stock.Evenements()
	if len(evs) != 2 || len(stock.EvenementsOuverts()) != 1 {
		t.Errorf("Evenements() = %+v", evs)
	}
	res := stock.Resultats()
	if !res.Actif || len(res.Scores) != 1 || res.Scores[0].Score != "24 - 10" {
		t.Errorf("Resultats() = %+v", res)
	}
}

func TestStockageLigneHorsBloc(t *testing.T) {
	dir := ecrireStockage(t, map[string]string{
		"bad.txt": "cle: valeur sans bloc\n",
	})
	stock := NouveauStockage(dir)
	if err := stock.Recharger(); err == nil {
		t.Error("une erreur était attendue pour une ligne hors bloc")
	}
}

func TestSigneVerifie(t *testing.T) {
	sig := Signe("secret", "valeur")
	if !VerifieSignature("secret", "valeur", sig) {
		t.Error("la signature devrait être valide")
	}
	if VerifieSignature("secret", "valeur", Signe("autre", "valeur")) {
		t.Error("la signature ne devrait pas être valide avec un autre secret")
	}
	if VerifieSignature("secret", "autre", sig) {
		t.Error("la signature ne devrait pas être valide pour une autre valeur")
	}
}
