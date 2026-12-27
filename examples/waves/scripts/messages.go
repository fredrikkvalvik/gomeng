package scripts

// Damage hurts the entity it is sent to.
type Damage struct{ Amount int }

// Target tells a shot which entity to fly to.
type Target struct{ Entity string }

// EnemyDied is announced by an enemy that has no health left.
type EnemyDied struct{ Reward int }

// GoldAsked is announced by who wants to know how much gold there is.
type GoldAsked struct{}

// GoldChanged is announced by the bank when the gold changes or is asked for.
type GoldChanged struct{ Gold int }
