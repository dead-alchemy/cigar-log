package store

// Smoke is one time you smoked a cigar. CigarName and CigarSize come from a
// join, so the history list doesn't need a second request.
type Smoke struct {
	ID            int64  `json:"id"`
	CigarID       int64  `json:"cigarId"`
	CigarName     string `json:"cigarName"`
	CigarSize     string `json:"cigarSize"`
	SmokedOn      string `json:"smokedOn"` // YYYY-MM-DD
	Rating        int    `json:"rating"`   // 1 to 5
	Notes         string `json:"notes"`
	WouldBuyAgain bool   `json:"wouldBuyAgain"`
}
