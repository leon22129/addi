package utils

import (
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// BuildVendorSearchQuery constructs a SQL query for vendor search based on URL query parameters
func BuildVendorSearchQuery(params url.Values) (string, []interface{}, error) {
	var conditions []string
	var args []interface{}
	var orderBy string

	// Validate query parameters
	if err := validateQueryParams(params); err != nil {
		return "", nil, err
	}

	// Base query
	query := "SELECT * FROM vendor"

	// Handle search filters
	if err := appendSearchConditions(params, &conditions, &args); err != nil {
		return "", nil, err
	}

	// Handle ordering
	if orderByParam := params.Get("orderby.updated_at.asc"); orderByParam != "" {
		orderBy = "ORDER BY updated_at ASC"
	} else if orderByParamDesc := params.Get("orderby.updated_at.desc"); orderByParamDesc != "" {
		orderBy = "ORDER BY updated_at DESC"
	}

	// Append ordering if set
	if orderBy != "" {
		query += " " + orderBy
	}

	// Append conditions to the query
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	return query, args, nil
}

func appendSearchConditions(params url.Values, conditions *[]string, args *[]interface{}) error {
	searchFilters := map[string]func(string, *[]string, *[]interface{}) error{
		"search.name.contains":        createSearchCondition("vendor_name", "LIKE", true),
		"search.name.equals":          createSearchCondition("vendor_name", "=", false),
		"search.name.notcontains":     createSearchCondition("vendor_name", "NOT LIKE", true),
		"search.name.notequals":       createSearchCondition("vendor_name", "!=", false),
		"search.updated_at.gt":        createSearchCondition("updated_at", ">", false),
		"search.updated_at.gte":       createSearchCondition("updated_at", ">=", false),
		"search.updated_at.lt":        createSearchCondition("updated_at", "<", false),
		"search.updated_at.lte":       createSearchCondition("updated_at", "<=", false),
		"search.updated_at.equals":    createSearchCondition("updated_at", "=", false),
		"search.created_at.gt":        createSearchCondition("created_at", ">", false),
		"search.created_at.lt":        createSearchCondition("created_at", "<", false),
		"search.updated_by.equals":    createSearchCondition("updated_by", "=", false),
		"search.updated_by.notequals": createSearchCondition("updated_by", "!=", false),
	}

	keys := make([]string, 0, len(searchFilters))
	for key := range searchFilters {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	for _, key := range keys {
		value := params.Get(key)
		if value != "" {
			if err := searchFilters[key](value, conditions, args); err != nil {
				return err
			}
		}
	}

	return nil
}

func createSearchCondition(field, operator string, isLike bool) func(value string, conditions *[]string, args *[]interface{}) error {
	return func(value string, conditions *[]string, args *[]interface{}) error {
		if isLike {
			*conditions = append(*conditions, fmt.Sprintf("LOWER(%s) %s LOWER(?)", field, operator))
			*args = append(*args, "%"+value+"%")
		} else {
			*conditions = append(*conditions, fmt.Sprintf("%s %s ?", field, operator))
			*args = append(*args, value)
		}
		return nil
	}
}

func validateQueryParams(queryParams url.Values) error {
	// Validate Operator
	if err := validateSearchOperators(queryParams); err != nil {
		return err
	}

	// Validate Date Format
	if err := validateDateFields(queryParams); err != nil {
		return err
	}

	// Validate Limit Value
	if limitStr := queryParams.Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err != nil || limit <= 0 {
			return fmt.Errorf("invalid limit value")
		}
	}

	// Validate Order Direction
	if err := validateOrderDirection(queryParams); err != nil {
		return err
	}

	// Check for SQL injection patterns
	if err := isSuspicious(queryParams); err != nil {
		return err
	}

	return nil
}

func validateSearchOperators(queryParams url.Values) error {
	for key := range queryParams {
		if strings.HasPrefix(key, "search.name") {
			if err := validateSearchNameOperator(key); err != nil {
				return err
			}
		}
		if strings.HasPrefix(key, "search.updated_at") {
			if err := validateSearchDateOperator(key); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateSearchNameOperator(key string) error {
	validOperators := []string{"contains", "equals", "notcontains", "notequals"}
	for _, op := range validOperators {
		if strings.Contains(key, op) {
			return nil
		}
	}
	return fmt.Errorf("invalid operator for %s", key)
}

func validateSearchDateOperator(key string) error {
	validDateOperators := []string{"gt", "gte", "lt", "lte", "equals"}
	for _, op := range validDateOperators {
		if strings.Contains(key, op) {
			return nil
		}
	}
	return fmt.Errorf("invalid date operator for %s", key)
}

func validateDateFields(queryParams url.Values) error {
	for key, value := range queryParams {
		if strings.HasPrefix(key, "search.updated_at") || strings.HasPrefix(key, "search.created_at") {
			if err := validDateFormat(value[0]); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateOrderDirection(queryParams url.Values) error {
	orderByParam := queryParams.Get("orderby.updated_at.asc")
	if orderByParam != "" {
		if orderByParam != "true" {
			return fmt.Errorf("invalid ordering direction")
		}
	}

	orderByParamDesc := queryParams.Get("orderby.updated_at.desc")
	if orderByParamDesc != "" {
		if orderByParamDesc != "true" {
			return fmt.Errorf("invalid ordering direction")
		}
	}
	return nil
}

func isSuspicious(queryParams url.Values) error {
	if strings.Contains(queryParams.Encode(), "DROP") || strings.Contains(queryParams.Encode(), "--") || strings.Contains(queryParams.Encode(), ";") {
		return fmt.Errorf("SQL injection attempt detected in query parameters")
	}
	return nil
}

func validDateFormat(date string) error {
	_, err := time.Parse("2006-01-02", date)
	if err != nil {
		return fmt.Errorf("invalid date format for %s", date)
	}
	return nil
}
