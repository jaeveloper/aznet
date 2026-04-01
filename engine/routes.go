package engine

type Route struct {
	Name    string
	Address string
	NextHop string
	Source  string // "User" or "BGP"
}
