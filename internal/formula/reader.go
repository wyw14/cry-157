package formula

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/wyw14/cry-157/internal/model"
)

func Parse(reader io.Reader) ([]model.Formula, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	result := make([]model.Formula, 0)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		formula, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("formula line %d: %w", lineNumber, err)
		}
		result = append(result, formula)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("formula scan: %w", err)
	}
	return result, nil
}

func parseLine(line string) (model.Formula, error) {
	parts := strings.Split(line, "|")
	if len(parts) != 6 {
		return model.Formula{}, errors.New("expected six formula fields")
	}
	temperature, err := strconv.ParseFloat(parts[2], 64)
	if err != nil {
		return model.Formula{}, err
	}
	dwell, err := strconv.ParseInt(parts[3], 10, 64)
	if err != nil {
		return model.Formula{}, err
	}
	ingredients, err := parseIngredients(parts[5])
	if err != nil {
		return model.Formula{}, err
	}
	value := model.Formula{ID: parts[0], Revision: uuid.New(), Name: parts[1], TargetTemp: temperature, DwellMillis: dwell, DieCode: parts[4], Ingredients: ingredients}
	if err := value.Validate(); err != nil {
		return model.Formula{}, err
	}
	return value, nil
}

func parseIngredients(text string) ([]model.Ingredient, error) {
	items := strings.Split(text, ",")
	result := make([]model.Ingredient, 0, len(items))
	for _, item := range items {
		fields := strings.Split(item, ":")
		if len(fields) != 3 {
			return nil, errors.New("ingredient must contain name, bin and ratio")
		}
		ratio, err := strconv.ParseFloat(fields[2], 64)
		if err != nil {
			return nil, err
		}
		result = append(result, model.Ingredient{Name: fields[0], Bin: fields[1], Ratio: ratio})
	}
	return result, nil
}
