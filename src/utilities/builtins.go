package utilities

import (
	"EngineWorker/src/engine"

	ece "github.com/D-Gine/ECE"
	"go.starlark.net/starlark"
)

// EmitBuiltin is a builtin to emit an event from a starlark script
func EmitBuiltin(reg *ece.Registry) *starlark.Builtin {
	return starlark.NewBuiltin("emit", func(
		thread *starlark.Thread,
		b *starlark.Builtin,
		args starlark.Tuple,
		kwargs []starlark.Tuple,
	) (starlark.Value, error) {
		var name string

		if err := starlark.UnpackPositionalArgs("event", args, nil, 1, &name); err != nil {
			return starlark.MakeInt(-1), err
		}

		event := &APIEvent{Name: name, Metadata: map[string]any{}}
		event.Name = name

		for _, kv := range kwargs {
			v, err := StarlarkToGo(kv[1])
			if err == nil {
				event.Metadata[string(kv[0].(starlark.String))] = v
			}
		}
		reg.EmitEventByName(event.Name, *event)
		return starlark.MakeInt(0), nil
	})
}

func safeGetComponent(sa *ece.SparseArray[engine.Component], entityID int) (engine.Component, bool) {
	if sa == nil || entityID < 0 {
		return engine.Component{}, false
	}
	var res engine.Component
	var ok bool
	func() {
		defer func() {
			if recover() != nil {
				ok = false
			}
		}()
		val, err := sa.Get(entityID)
		if err == nil {
			res = val
			ok = true
		}
	}()
	return res, ok
}

// GetComponentBuiltin : get_component(entity_uuid, name) -> value | None
func GetComponentBuiltin(reg *ece.Registry, idx *engine.EntityIndex) *starlark.Builtin {
	return starlark.NewBuiltin("get_component", func(
		thread *starlark.Thread,
		b *starlark.Builtin,
		args starlark.Tuple,
		kwargs []starlark.Tuple,
	) (starlark.Value, error) {
		var entityUUID string
		var name string
		if err := starlark.UnpackPositionalArgs("get_component", args, kwargs, 2, &entityUUID, &name); err != nil {
			return starlark.None, err
		}

		entityID, ok := idx.GetID(entityUUID)
		if !ok {
			return starlark.None, nil
		}

		sa := reg.GetComponentsByName[engine.Component](name)
		comp, ok := safeGetComponent(sa, entityID)
		if !ok {
			return starlark.None, nil
		}
		return GoToStarlark(comp.Value)
	})
}

// RemoveComponentBuiltin : remove_component(entity_uuid, name)
func RemoveComponentBuiltin(reg *ece.Registry, idx *engine.EntityIndex) *starlark.Builtin {
	return starlark.NewBuiltin("remove_component", func(
		thread *starlark.Thread,
		b *starlark.Builtin,
		args starlark.Tuple,
		kwargs []starlark.Tuple,
	) (starlark.Value, error) {
		var entityUUID string
		var name string
		if err := starlark.UnpackPositionalArgs("remove_component", args, kwargs, 2, &entityUUID, &name); err != nil {
			return starlark.MakeInt(-1), err
		}

		entityID, ok := idx.GetID(entityUUID)
		if !ok {
			return starlark.MakeInt(0), nil
		}

		sa := reg.GetComponentsByName[engine.Component](name)
		if sa != nil {
			if err := sa.Remove(entityID); err != nil {
				return starlark.MakeInt(-1), err
			}
		}
		return starlark.MakeInt(0), nil
	})
}
