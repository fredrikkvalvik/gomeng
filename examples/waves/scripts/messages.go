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

// The rest are for a script itself, when something it waits for is due.

// EnemyDue is when the next enemy comes.
type EnemyDue struct{}

// Loaded is when a tower can shoot again.
type Loaded struct{}

// TimeIsUp is when a scene is over.
type TimeIsUp struct{}
