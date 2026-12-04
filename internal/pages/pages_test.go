package pages

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gumbel/internal/kernel"
)

func nouveauServeurTest(t *testing.T) *httptest.Server {
	t.Helper()
	cfg := kernel.Config{
		Port:          0,
		Nom:           "Test",
		CheminContenu: "../../contenu",
	}
	n, err := kernel.NouveauNoyau(cfg)
	if err != nil {
		t.Fatalf("NouveauNoyau: %v", err)
	}
	return httptest.NewServer(NewRouter(n))
}

func get(t *testing.T, srv *httptest.Server, chemin string) (int, string) {
	t.Helper()
	resp, err := http.Get(srv.URL + chemin)
	if err != nil {
		t.Fatalf("GET %s: %v", chemin, err)
	}
	defer resp.Body.Close()
	corps, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(corps)
}

func TestAccueil(t *testing.T) {
	srv := nouveauServeurTest(t)
	defer srv.Close()
	code, corps := get(t, srv, "/")
	if code != http.StatusOK {
		t.Fatalf("accueil: code %d", code)
	}
	for _, attendu := range []string{"Rugby", "Natation", "Résultats du week-end", "Inscriptions compétitions", "TOSS"} {
		if !strings.Contains(corps, attendu) {
			t.Errorf("accueil: %q absent du corps", attendu)
		}
	}
}

func TestPagesExistantes(t *testing.T) {
	srv := nouveauServeurTest(t)
	defer srv.Close()
	for _, chemin := range []string{
		"/sports", "/sport/rugby", "/bds", "/evenements", "/competitions",
		"/actus", "/clubs", "/connexion", "/inscription", "/compte",
		"/admin", "/mentions-legales", "/sante", "/assets/logo.png", "/assets/style.css",
	} {
		code, _ := get(t, srv, chemin)
		if code != http.StatusOK {
			t.Errorf("GET %s: code %d, veut 200", chemin, code)
		}
	}
}

func TestSportInconnu404(t *testing.T) {
	srv := nouveauServeurTest(t)
	defer srv.Close()
	code, _ := get(t, srv, "/sport/inconnu")
	if code != http.StatusNotFound {
		t.Errorf("sport inconnu: code %d, veut 404", code)
	}
}

func TestInscriptionConfirmation(t *testing.T) {
	srv := nouveauServeurTest(t)
	defer srv.Close()
	resp, err := http.PostForm(srv.URL+"/inscription", map[string][]string{
		"nom": {"Dupont"}, "prenom": {"Jean"}, "email": {"jean@ensiie.fr"},
		"genre": {"m"}, "cursus": {"FISE"}, "mdp": {"secret123"}, "mdp2": {"secret123"},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	corps, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /inscription: code %d", resp.StatusCode)
	}
	if !strings.Contains(string(corps), "a été prise en compte") {
		t.Error("le message de confirmation d'inscription est absent")
	}
}

func TestPageBdsMembres(t *testing.T) {
	srv := nouveauServeurTest(t)
	defer srv.Close()
	code, corps := get(t, srv, "/bds")
	if code != http.StatusOK {
		t.Fatalf("/bds: code %d", code)
	}
	// Élément [17] de la maquette : photo du membre + fonction.
	for _, attendu := range []string{"photo-responsable", "Président", "Charly"} {
		if !strings.Contains(corps, attendu) {
			t.Errorf("/bds: %q absent du corps", attendu)
		}
	}
}

func TestSante(t *testing.T) {
	srv := nouveauServeurTest(t)
	defer srv.Close()
	code, corps := get(t, srv, "/sante")
	if code != http.StatusOK || strings.TrimSpace(corps) != "OK" {
		t.Errorf("/sante: code %d corps %q", code, corps)
	}
}
