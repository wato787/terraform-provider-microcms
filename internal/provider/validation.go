package provider

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

var validationKeys = map[string]string{
	"textSizeLimitValidation":          "textSize",
	"numberSizeLimitValidation":        "numberSize",
	"imageSizeValidation":              "imageSize",
	"relationListCountLimitValidation": "relationListCount",
	"repeaterCountLimitValidation":     "repeatCount",
	"patternMatchValidation":           "regexp",
}

func validateLimits(key string, value any) error {
	inner := validationKeys[key]
	wrapper, _ := value.(map[string]any)
	bounds, _ := wrapper[inner].(map[string]any)
	if len(wrapper) != 1 || len(bounds) == 0 {
		return fmt.Errorf("expected %s.%s", key, inner)
	}
	if inner == "regexp" {
		pattern, _ := bounds["pattern"].(string)
		if _, err := regexp.Compile(pattern); pattern == "" || err != nil {
			return errors.New("expected a valid RE2 pattern")
		}
		for name, v := range bounds {
			if name == "pattern" {
				continue
			}
			flags, ok := v.(string)
			if name != "flags" || v != nil && (!ok || flags == "" || strings.Trim(flags, "gimsuy") != "") {
				return errors.New("invalid regexp flags")
			}
		}
		return nil
	}
	values := map[string]int64{}
	for k, v := range bounds {
		if inner == "imageSize" {
			if k != "width" && k != "height" {
				return errors.New("expected image width or height")
			}
		} else if k != "min" && k != "max" {
			return fmt.Errorf("unexpected %s property", inner)
		}
		if v == nil {
			continue
		}
		number, ok := v.(json.Number)
		n, err := number.Int64()
		if !ok || err != nil || n < -9007199254740991 || n > 9007199254740991 {
			return fmt.Errorf("invalid integer in %s", inner)
		}
		if inner != "numberSize" && (n < 0 || n == 0 && k != "min") {
			return fmt.Errorf("invalid %s bound", inner)
		}
		values[k] = n
	}
	min, hasMin := values["min"]
	max, hasMax := values["max"]
	if len(values) == 0 || hasMin && hasMax && min > max {
		return fmt.Errorf("invalid or empty %s range", inner)
	}
	return nil
}

func checkOptions(kind string, p map[string]any) error {
	for k, v := range p {
		if v == nil {
			continue
		}
		if validationKeys[k] != "" {
			if err := validateLimits(k, v); err != nil {
				return err
			}
		}
		switch k {
		case "richEditorV2Options":
			items, _ := v.([]any)
			if len(items) == 0 {
				return errors.New("empty toolbar")
			}
			seen := map[string]bool{}
			for _, item := range items {
				name, _ := item.(string)
				if !slices.Contains(toolbar, name) || seen[name] {
					return errors.New("unknown or duplicate toolbar option")
				}
				seen[name] = true
			}
		case "mediaListLayout":
			value, _ := v.(string)
			if !slices.Contains([]string{"HORIZONTAL_SCROLL", "GRID_2", "GRID_3", "GRID_4"}, value) {
				return errors.New("invalid mediaListLayout")
			}
		case "richEditorV2HideColorPicker", "dateFormat":
			if _, ok := v.(bool); !ok {
				return fmt.Errorf("%s must be boolean", k)
			}
		case "initialValue":
			switch kind {
			case "boolean":
				if _, ok := v.(bool); !ok {
					return errors.New("expected boolean initialValue")
				}
			case "number":
				if _, ok := v.(json.Number); !ok {
					return errors.New("expected numeric initialValue")
				}
			case "select", "mediaList":
				items, ok := v.([]any)
				if !ok {
					return errors.New("expected array initialValue")
				}
				for _, item := range items {
					if _, ok := item.(string); !ok {
						return errors.New("expected string in initialValue")
					}
				}
			}
		}
	}
	return nil
}
