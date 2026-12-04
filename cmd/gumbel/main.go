package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"gumbel/internal/kernel"
	"gumbel/internal/pages"
)

func main() {
	cheminConf := os.Getenv("GUMBEL_CONF")
	if cheminConf == "" {
		cheminConf = "conf.txt"
	}

	cfg, err := kernel.ChargerConfig(cheminConf)
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	noyau, err := kernel.NouveauNoyau(cfg)
	if err != nil {
		log.Fatalf("noyau: %v", err)
	}

	serveur := &http.Server{
		Addr:    cfg.Adresse(),
		Handler: pages.NewRouter(noyau),
	}

	// Rechargement du contenu à chaud via SIGHUP (déploiement admin par SSH).
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGHUP)
		for range c {
			if err := noyau.Recharger(); err != nil {
				log.Printf("rechargement: %v", err)
			} else {
				log.Print("contenu rechargé (SIGHUP)")
			}
		}
	}()

	log.Printf("%s écoute sur %s", cfg.Nom, serveur.Addr)
	if err := serveur.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("serveur: %v", err)
	}
}
