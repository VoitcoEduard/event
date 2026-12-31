package services

import (
	"errors"
	"strings"

	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/utils"
)

var ErrUnsupportedTemplateType = errors.New("template type cannot be imported into an event")

// IsImportableTemplateType reports whether a library template type can be
// instantiated as an event module.
func IsImportableTemplateType(moduleType models.ModuleType) bool {
	switch moduleType {
	case models.ModuleTypeQuiz, models.ModuleTypeWrongPictures, models.ModuleTypeForm:
		return true
	default:
		return false
	}
}

// ModuleFromTemplate creates a fresh, inactive event module copied from a
// library template with regenerated item IDs so imported modules never share
// question, target, or step identifiers with the template or each other.
func ModuleFromTemplate(tpl *models.Template, customName string) (models.Module, error) {
	if tpl == nil {
		return models.Module{}, errors.New("template is required")
	}
	if !IsImportableTemplateType(tpl.ModuleType) {
		return models.Module{}, ErrUnsupportedTemplateType
	}

	data := cloneMapData(tpl.Data)
	regenerateTemplateItemIDs(tpl.ModuleType, data)

	name := strings.TrimSpace(customName)
	if name == "" {
		name = strings.TrimSpace(tpl.Name)
	}
	if name == "" {
		name = string(tpl.ModuleType)
	}

	return models.Module{
		ID:       utils.NewID(),
		Type:     tpl.ModuleType,
		Name:     name,
		IsActive: false,
		Data:     data,
	}, nil
}

func regenerateTemplateItemIDs(moduleType models.ModuleType, data map[string]any) {
	if data == nil {
		return
	}

	switch moduleType {
	case models.ModuleTypeQuiz, models.ModuleTypeWrongPictures:
		rawQuestions, ok := data["questions"].([]any)
		if !ok {
			return
		}
		for _, rawQ := range rawQuestions {
			q, ok := rawQ.(map[string]any)
			if !ok {
				continue
			}
			q["id"] = utils.NewID()
			if moduleType == models.ModuleTypeWrongPictures {
				q["type"] = string(models.ModuleTypeWrongPictures)
				if wpCfg, ok := q["wrongPictureConfig"].(map[string]any); ok {
					if targets, ok := wpCfg["targets"].([]any); ok {
						for _, rawTarget := range targets {
							target, ok := rawTarget.(map[string]any)
							if !ok {
								continue
							}
							if _, hasID := target["id"]; hasID {
								target["id"] = utils.NewID()
							}
						}
					}
				}
			}
		}
	case models.ModuleTypeForm:
		rawTimeline, ok := data["timeline"].([]any)
		if !ok {
			return
		}
		for _, rawStep := range rawTimeline {
			step, ok := rawStep.(map[string]any)
			if !ok {
				continue
			}
			step["id"] = utils.NewID()
		}
	}
}
