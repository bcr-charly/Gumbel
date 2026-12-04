package kernel

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config est la configuration de l'instance, lue dans conf.txt.
// La palette graphique n'y figure volontairement pas : elle est fixée dans le code.
type Config struct {
	Port              int
	Nom               string
	Domaine           string
	CheminContenu     string
	CheminBase        string
	DureeSessionJours int
	SecretSession     string
}

func defaut() Config {
	return Config{
		Port:              8080,
		Nom:               "BDS ENSIIE",
		Domaine:           "bds.iiens.net",
		CheminContenu:     "contenu",
		CheminBase:        "data/bds.db",
		DureeSessionJours: 30,
		SecretSession:     os.Getenv("GUMBEL_SECRET"),
	}
}

// ChargerConfig lit un fichier conf.txt au format "cle=valeur".
// Les lignes vides et les commentaires (#) sont ignorés.
func ChargerConfig(chemin string) (Config, error) {
	cfg := defaut()
	f, err := os.Open(chemin)
	if err != nil {
		return cfg, fmt.Errorf("ouverture de %s: %w", chemin, err)
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	ligne := 0
	for sc.Scan() {
		ligne++
		txt := strings.TrimSpace(sc.Text())
		if txt == "" || strings.HasPrefix(txt, "#") {
			continue
		}
		cle, valeur, ok := strings.Cut(txt, "=")
		if !ok {
			return cfg, fmt.Errorf("%s:%d: ligne invalide %q", chemin, ligne, txt)
		}
		cle = strings.TrimSpace(cle)
		valeur = strings.TrimSpace(valeur)
		var err error
		switch cle {
		case "port":
			cfg.Port, err = strconv.Atoi(valeur)
		case "nom":
			cfg.Nom = valeur
		case "domaine":
			cfg.Domaine = valeur
		case "chemin_contenu":
			cfg.CheminContenu = valeur
		case "chemin_base":
			cfg.CheminBase = valeur
		case "duree_session_jours":
			cfg.DureeSessionJours, err = strconv.Atoi(valeur)
		default:
			err = fmt.Errorf("clé inconnue %q", cle)
		}
		if err != nil {
			return cfg, fmt.Errorf("%s:%d: %w", chemin, ligne, err)
		}
	}
	if err := sc.Err(); err != nil {
		return cfg, err
	}
	if cfg.Port <= 0 || cfg.Port > 65535 {
		return cfg, fmt.Errorf("port invalide: %d", cfg.Port)
	}
	return cfg, nil
}

// Adresse renvoie l'adresse d'écoute du serveur HTTP.
func (c Config) Adresse() string {
	return fmt.Sprintf(":%d", c.Port)
}
