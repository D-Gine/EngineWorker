package room

import (
	"EngineWorker/src/database"
	"EngineWorker/src/debug"
	"EngineWorker/src/engine"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	ece "github.com/D-Gine/ECE"

	"github.com/gin-gonic/gin"
)

type Component = engine.Component

type Entity struct {
	Id          string      `json:"id"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Sc          []Component `json:"static_components"`
	Dc          []Component `json:"dynamic_components"`
}

func retreive_entities_rows() (*sql.Rows, error) {
	rows, err := database.DB.Query(`
		SELECT
			e.id, e.name, e.description,
			COALESCE(sc.scs, '[]'),
			COALESCE(dc.dcs, '[]')
		FROM entities as e
			LEFT JOIN LATERAL (
				SELECT json_agg(json_build_object(
			   		'id', sc.id,
					'name', sct.name,
			   		'type_id', sct.type_id,
			   		'value', sc.value
			   		)) AS scs
			   	FROM static_components as sc
			   		LEFT JOIN static_components_templates as sct
			   			on sc.template_id = sct.id
				WHERE sc.entity_id = e.id
			) sc ON true
			LEFT JOIN LATERAL (
				SELECT json_agg(json_build_object(
			   		'id', dc.id,
					'name', dct.name,
			   		'type_id', dct.type_id,
			   		'value', dc.value
			   		)) AS dcs
			   	FROM dynamic_components as dc
			   		LEFT JOIN dynamic_components_templates as dct
			   			on dc.template_id = dct.id
				WHERE dc.entity_id = e.id
			) dc ON true
		WHERE
			e.ruleset_id=$1
	`, database.Room.Rulest)
	return rows, err
}

func retreive_entities(rows *sql.Rows) (entities []Entity, err error) {
	defer func() {
		if closeErr := rows.Close(); closeErr != nil && err == nil {
			entities, err = nil, closeErr
		}
	}()

	for rows.Next() {
		var e Entity
		var scRaw, dcRaw []byte
		if err := rows.Scan(&e.Id, &e.Name, &e.Description, &scRaw, &dcRaw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(scRaw, &e.Sc); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(dcRaw, &e.Dc); err != nil {
			return nil, err
		}
		entities = append(entities, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return entities, nil
}

func add_component_for_entity(reg *ece.Registry, entityID int, entity Entity, comp Component) error {
	sa := reg.RegisterComponentByName[engine.Component](comp.Type_id)
	if err := sa.Remove(entityID); err != nil {
		return err
	}
	if err := reg.AddComponentByName(entityID, comp.Type_id, comp); err != nil {
		debug.ErrorMessage(fmt.Sprintf("could not add component '%s' to entity '%s'(number %d). %s", comp.Id, entity.Id, entityID, err.Error()))
		return err
	}
	debug.Message(fmt.Sprintf("Added component %s(%s) to %s(%d - %s)", comp.Name, comp.Type_id, entity.Name, entityID, entity.Id))
	return nil
}

func populate_registry(reg *ece.Registry, entityIndex *engine.EntityIndex, entities []Entity) error {
	for _, e := range entities {
		entityID := entityIndex.GetOrCreate(e.Id)
		for _, sc := range e.Sc {
			if err := add_component_for_entity(reg, entityID, e, sc); err != nil {
				return err
			}
		}
		for _, dc := range e.Dc {
			if err := add_component_for_entity(reg, entityID, e, dc); err != nil {
				return err
			}
		}
	}
	debug.Ok("done adding every components to registry")

	return nil
}

func RetreiveData(c *gin.Context) {
	if database.Room.Errored {
		c.JSON(http.StatusBadRequest, gin.H{"error": "rooms id are either missing or does not exist"})
		return
	}
	eng := c.MustGet("engine").(*engine.Engine)

	debug.Message("Retreiving row entities from database...")
	rows, err := retreive_entities_rows()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "retreiving raw entities from database... " + err.Error()})
		return
	}
	debug.Ok("row entities retreived")

	debug.Message("Entities data verifications...")
	entities, err := retreive_entities(rows)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "reading raw entities... " + err.Error()})
		return
	}
	debug.Ok("entities info and components verified")

	debug.Message("Populating registry with retrieved entities")
	err = engine.Ask(eng, func(r *ece.Registry) error {
		return populate_registry(r, eng.Entities(), entities)
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "inserting data into registry... " + err.Error()})
		return
	}
	debug.Success("registry populated")

	// TODO change return status ?
	c.JSON(http.StatusAccepted, nil)
}
