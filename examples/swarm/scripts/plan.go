package scripts

// bossTime is when the boss comes, in seconds. It is the last thing in the plan.
const bossTime = 600

// stream is a kind of enemy that keeps coming for a part of the run.
type stream struct {
	Kind     string
	From, To float64 // seconds since the start
	Every    float64 // seconds from one group to the next
	Count    int     // how many are in a group
}

// streams can overlap. Those that go on for longer than bossTime are there
// during the fight with the boss.
var streams = []stream{
	{Kind: "blob", From: 0, To: 60, Every: 0.9, Count: 1},
	{Kind: "blob", From: 40, To: 200, Every: 1.8, Count: 4},
	{Kind: "bat", From: 60, To: 150, Every: 2.5, Count: 3},
	{Kind: "skull", From: 120, To: 300, Every: 2.2, Count: 2},
	{Kind: "bat", From: 150, To: 300, Every: 3, Count: 4},
	{Kind: "spitter", From: 180, To: 420, Every: 4, Count: 1},
	{Kind: "blob", From: 200, To: 300, Every: 1.2, Count: 5},
	{Kind: "blob", From: 300, To: 420, Every: 1, Count: 9},
	{Kind: "bat", From: 300, To: 420, Every: 2, Count: 6},
	{Kind: "brute", From: 250, To: 400, Every: 7, Count: 1},
	{Kind: "skull", From: 300, To: 420, Every: 1.4, Count: 7},
	{Kind: "skull", From: 420, To: 590, Every: 1.3, Count: 14},
	{Kind: "brute", From: 400, To: 590, Every: 4, Count: 4},
	{Kind: "blob", From: 420, To: 590, Every: 1, Count: 16},
	{Kind: "spitter", From: 420, To: 590, Every: 3, Count: 2},
	{Kind: "bat", From: 420, To: 590, Every: 1.5, Count: 13},
	{Kind: "skull", From: 602, To: 6000, Every: 2, Count: 6},
	{Kind: "blob", From: 602, To: 6000, Every: 1, Count: 5},
}

// surprise is something that happens once.
type surprise struct {
	At    float64 // seconds since the start
	Kind  string
	Count int
	Words string
}

// surprises must be in the order of their time.
var surprises = []surprise{
	{At: 90, Kind: "blob", Count: 22, Words: "They are all around you!"},
	{At: 210, Kind: "bat", Count: 26, Words: "A cloud of bats!"},
	{At: 330, Kind: "skull", Count: 45, Words: "The dead rise!"},
	{At: 450, Kind: "brute", Count: 12, Words: "The ground trembles!"},
	{At: 540, Kind: "skull", Count: 110, Words: "Hold on!"},
	{At: bossTime, Kind: "reaper", Count: 1, Words: "The Reaper has come for you"},
}

// toughAt says how many times their health enemies have at a time.
func toughAt(seconds float64) float64 {
	return 1 + seconds/150 + seconds*seconds/80000
}
