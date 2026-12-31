package handlers

import (
	"encoding/json"

	"github.com/user/go-expo-sample/backend/models"
)

func publicModule(module models.Module) models.Module {
	if module.Type != models.ModuleTypeSimpleQuiz && module.Type != models.ModuleTypeQuiz && module.Type != models.ModuleTypeWrongPictures && module.Type != models.ModuleTypeTeams && module.Type != models.ModuleTypeSupplyHunt {
		return module
	}
	data, err := json.Marshal(module.Data)
	if err != nil {
		module.Data = nil
		return module
	}
	var filtered map[string]any
	if err := json.Unmarshal(data, &filtered); err != nil {
		module.Data = nil
		return module
	}
	if module.Type == models.ModuleTypeTeams {
		delete(filtered, "quizPresentation")
		module.Data = filtered
		return module
	}
	delete(filtered, "judgeToken")
	delete(filtered, "questions")
	if module.Type == models.ModuleTypeSupplyHunt {
		if rawSH, ok := filtered["supplyHunt"].(map[string]any); ok {
			delete(rawSH, "scans")
		}
	}
	module.Data = filtered
	return module
}

func publicEvent(event models.Event) models.Event {
	event.OwnerUserID = ""
	event.SourceTemplateID = ""
	modules := make([]models.Module, len(event.Modules))
	for i, module := range event.Modules {
		modules[i] = publicModule(module)
	}
	event.Modules = modules
	return event
}
