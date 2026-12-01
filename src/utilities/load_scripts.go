package utilities

import (
	"EngineWorker/src/debug"
	"EngineWorker/src/engine"
	"fmt"
	"time"

	ece "github.com/D-Gine/ECE"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

const (
	maxExecutionSteps = 100_000
	scriptTimeout     = 5 * time.Second
)

func load_globals(predeclared *starlark.StringDict, ev APIEvent) {
	(*predeclared)["event_name"] = starlark.String(ev.Name)

	for k, v := range ev.Metadata {
		sv, err := GoToStarlark(v)
		if err != nil {
			debug.Error(fmt.Errorf("%s", err.Error()+"In event "+ev.Name))
			return
		}
		(*predeclared)[k] = sv
	}

}

// Load_scripts executes a starlark script that can access all the attributes of an event given in parameter
func Load_scripts(reg *ece.Registry, idx *engine.EntityIndex, event ece.Event, script string) {
	thread := &starlark.Thread{Name: "Script thread"}
	thread.SetMaxExecutionSteps(maxExecutionSteps)

	timer := time.AfterFunc(scriptTimeout, func() {
		thread.Cancel("script execution timed out")
	})
	defer timer.Stop()

	ev, ok := event.(APIEvent)

	predeclared := starlark.StringDict{
		"emit":             EmitBuiltin(reg),
		"get_component":    GetComponentBuiltin(reg, idx),
		"remove_component": RemoveComponentBuiltin(reg, idx),
	}
	if ok {
		load_globals(&predeclared, ev)
	} else {
		println("event is not an APIEvent:", fmt.Sprintf("%T", event))
	}

	_, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "script.star", script, predeclared)
	if err != nil {
		debug.Error(err)
		return
	}
}
