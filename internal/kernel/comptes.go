package kernel

// Phase 1A : pas de comptes en base. Les statuts sont définis dès maintenant
// pour que la phase 1B (SQLite, validation admin) parte sur des bases stables.

type StatutCompte string

const (
	StatutAttente StatutCompte = "attente"
	StatutActif   StatutCompte = "actif"
	StatutRefuse  StatutCompte = "refuse"
)
