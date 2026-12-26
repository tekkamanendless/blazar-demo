module github.com/tekkamanendless/blazar-demo

go 1.27.4

require (
	github.com/go-app-blazar/blazar v0.7.16
	github.com/go-app-blazar/googleoauthjs v0.1.1
	github.com/go-app-blazar/router v0.3.1
	github.com/go-app-blazar/tabler-font v0.1.2
	github.com/joho/godotenv v1.5.1
	github.com/lmittmann/tint v1.2.1
	github.com/mattn/go-isatty v0.0.24
	github.com/maxence-charriere/go-app/v11 v11.1.5
)

require (
	github.com/go-app-blazar/appvalue v0.1.4 // indirect
	github.com/google/uuid v1.6.0 // indirect
	golang.org/x/sys v0.49.0 // indirect
	golang.org/x/text v0.43.0 // indirect
)

//replace github.com/go-app-blazar/blazar => ../../go-app-blazar/blazar
//replace github.com/go-app-blazar/router => ../../go-app-blazar/router
