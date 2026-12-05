package migrate

// Updater is used for data upgrades that require business logic.
type Updater interface {
	Upgrade() error
	Version() string
}
