package engine

type RouteTable struct {
	Name                  string
	Routes                []Route
	DisableBGPPropagation bool
}
