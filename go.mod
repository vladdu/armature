module webui

// The patch component is not a preference. glaze declares go 1.26.5, and a
// module cannot require less than its dependencies, so this is the real floor.
// See the requirements note in README.md.
go 1.27

require (
	github.com/crgimenes/glaze v0.0.54
	github.com/maxence-charriere/go-app/v11 v11.0.5
)

require (
	github.com/ebitengine/purego v0.10.2 // indirect
	github.com/google/uuid v1.6.0 // indirect
)
