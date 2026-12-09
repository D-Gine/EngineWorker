package room

import (
	"EngineWorker/src/database"
	"EngineWorker/src/debug"
	"EngineWorker/src/engine"
	"fmt"
	"net/http"

	ece "github.com/D-Gine/ECE"
	"github.com/gin-gonic/gin"
)

func getEntityComponents(r *ece.Registry, e int) map[string]Component {
	debug.Message("Retreiving components:")
	cmpts := make(map[string]Component)
	names := r.GetEveryComponentsName()
	for _, name := range names {
		raw, err := r.GetComponentsByName[Component](name).Get(e)
		if err == nil {
			cmpts[name] = raw
			debug.Message(fmt.Sprintf("\t%s(%s) - type_id:%s", raw.Name, raw.Id, raw.Type_id))
		}
	}
	return cmpts
}

func updateEntityComponentsToDb(cmpts map[string]Component) {
	debug.Message("Updating entity components to database...")
	for _, cmpt := range cmpts {
		var exists bool
		err := database.DB.QueryRow(`
			SELECT EXISTS (
				SELECT 1 FROM dynamic_components
				WHERE id = $1
			)`, cmpt.Id,
		).Scan(&exists)
		if err != nil {
			debug.Error(err)
		}
		if !exists {
			continue
		}
		_, err = database.DB.Exec(`
			UPDATE dynamic_components SET value = $1
			`, cmpt.Value)
		if err != nil {
			debug.Error(err)
		}
		debug.Ok(fmt.Sprintf("\tupdated %s(%s) component", cmpt.Name, cmpt.Id))
	}
}

func saveRegistryToDb(r *ece.Registry) {
	debug.Message("Updating database entities")
	for e := range r.GetMaxEntity() + 1 {
		debug.Message(fmt.Sprintf("Updating entity '%d' to database...", e))
		cmpts := getEntityComponents(r, e)
		updateEntityComponentsToDb(cmpts)
		debug.Ok(fmt.Sprintf("entity '%d' updated", e))
	}
	debug.Success("done updating entities to database")
}

func SaveData(c *gin.Context) {
	if database.Room.Errored {
		c.JSON(http.StatusBadRequest, gin.H{"error": "rooms id are either missing or does not exist"})
		return
	}

	eng := c.MustGet("engine").(*engine.Engine)
	debug.Message("Adding saving registry to queue...")
	eng.Do(saveRegistryToDb)

	c.JSON(http.StatusAccepted, gin.H{"result": "added registry saving to queue"})
}
