package parse

// HandlerRank says how surely a function beside a path is its handler. The lowest rank wins.
type HandlerRank int

const (
	// HandlerByName is the rank of a function under the name handler. No other word says
	// what a function is for: view and endpoint mean a template or a name as often.
	HandlerByName HandlerRank = iota
	// HandlerByPosition is the rank of a function without a name.
	HandlerByPosition
	// HandlerByOtherName is the rank of a function under any other name.
	HandlerByOtherName
)

// HandlerRankOf returns the rank of a function that stands under the name of an argument or
// the key of an array. The name is empty for one by position. Of several functions with
// the same rank Python takes the last one and PHP the first.
func HandlerRankOf(name string) HandlerRank {
	switch name {
	case "handler":
		return HandlerByName
	case "":
		return HandlerByPosition
	}
	return HandlerByOtherName
}
