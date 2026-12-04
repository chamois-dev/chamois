package main

import (
	"log"

	"github.com/chamois-dev/chamois/internal/app"
	_ "modernc.org/sqlite"
)

//	@title			Chamois API
//	@version		1.0
//	@description	An online-survey platform.
//	@termsOfService	https://github.com/chamois-dev/chamois

//	@contact.name	GitHub Issues
//	@contact.url	https://github.com/chamois-dev/chamois/issues

//	@license.name	Apache 2.0
//	@license.url	http://www.apache.org/licenses/LICENSE-2.0

// @tag.name			survey
// @tag.description	Survey submission and query.
func main() {
	app, err := app.New()
	if err != nil {
		log.Fatal(err)
	}

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
