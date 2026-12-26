package main
import (
	_ "github.com/durachyo/mongo-dumper-se/internal"
	"github.com/durachyo/mongo-dumper-se/cmd/mongo-backup/app"
)
func main() {
	app.Run()
}
