package kernel

// Noyau est le cœur de l'application : configuration + stockage du contenu.
// Il ne connaît ni HTTP ni HTML.
type Noyau struct {
	cfg   Config
	stock *Stockage
}

func NouveauNoyau(cfg Config) (*Noyau, error) {
	stock := NouveauStockage(cfg.CheminContenu)
	if err := stock.Recharger(); err != nil {
		return nil, err
	}
	return &Noyau{cfg: cfg, stock: stock}, nil
}

func (n *Noyau) Config() Config { return n.cfg }

func (n *Noyau) Stockage() *Stockage { return n.stock }

// Recharger relit les fichiers de contenu (déclenché par SIGHUP).
func (n *Noyau) Recharger() error { return n.stock.Recharger() }

// Sante vaut vrai si le contenu est chargé (healthcheck /sante).
func (n *Noyau) Sante() bool { return n.stock.Pret() }
