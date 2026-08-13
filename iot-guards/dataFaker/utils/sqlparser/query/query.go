package query

import (
	"fmt"
	"github.com/gogf/gf/util/gconv"
	"github.com/gogf/gf/v2/os/gtime"
	"time"
)

// Query represents a parsed query
type Query struct {
	Type              Type
	TableName         []string
	Conditions        []Condition
	Updates           map[string]string
	Inserts           [][]string
	Fields            []string // Used for SELECT (i.e. SELECTed field names) and INSERT (INSERTEDed field names)
	Aliases           map[string]string
	Function          []string
	OrderByName       string
	OrderByOption     string
	GroupByName       string
	GroupByOption     string
	GroupByFillOption string
	LimitValue        int
}

// Type is the type of SQL query, e.g. SELECT/UPDATE
type Type int

const (
	// UnknownType is the zero value for a Type
	UnknownType Type = iota
	// Select represents a SELECT query
	Select
	// Update represents an UPDATE query
	Update
	// Insert represents an INSERT query
	Insert
	// Delete represents a DELETE query
	Delete
)

// TypeString is a string slice with the names of all types in order
var TypeString = []string{
	"UnknownType",
	"Select",
	"Update",
	"Insert",
	"Delete",
}

// Operator is between operands in a condition
type Operator int

const (
	// UnknownOperator is the zero value for an Operator
	UnknownOperator Operator = iota
	// Eq -> "="
	Eq
	// Ne -> "!="
	Ne
	// Gt -> ">"
	Gt
	// Lt -> "<"
	Lt
	// Gte -> ">="
	Gte
	// Lte -> "<="
	Lte
)

// OperatorString is a string slice with the names of all operators in order
var OperatorString = []string{
	"UnknownOperator",
	"Eq",
	"Ne",
	"Gt",
	"Lt",
	"Gte",
	"Lte",
}

// Condition is a single boolean condition in a WHERE clause
type Condition struct {
	// Operand1 is the left hand side operand
	Operand1 string
	// Operand1IsField determines if Operand1 is a literal or a field name
	Operand1IsField bool
	// Operator is e.g. "=", ">"
	Operator Operator
	// Operand1 is the right hand side operand
	Operand2 string
	// Operand2IsField determines if Operand2 is a literal or a field name
	Operand2IsField bool
}

func (q Query) GetGroupSetpTime() time.Duration {
	if len(q.GroupByOption) == 0 {
		return 5 * time.Minute
	}
	s := q.GroupByOption[len(q.GroupByOption)-1:]
	m := gconv.Int(q.GroupByOption[:len(q.GroupByOption)-1])
	switch s {
	case "m":
		return time.Duration(m) * time.Minute
	case "h":
		return time.Duration(m) * time.Hour
	case "d":
		return time.Duration(m) * time.Hour * 24
	default:
		return 5 * time.Minute
	}
}

func (q Query) GetSeriesDate() (seriesDate []*gtime.Time, err error) {
	if len(q.Conditions) == 0 {
		return []*gtime.Time{gtime.Now()}, nil
	}
	//处理query逻辑，生成时间点数组
	if q.LimitValue == 1 || len(q.Conditions) == 1 {
		seriesDate = append(seriesDate, gtime.Now())
	} else if q.LimitValue > 0 {
		start := gtime.Now().Add(-1 * time.Duration(q.LimitValue) * time.Minute)
		for start.Unix() <= gtime.Now().Unix() {
			seriesDate = append(seriesDate, start)
			start = start.Add(15 * time.Minute)
		}
	} else if len(q.Conditions) > 1 {
		var qTime []*gtime.Time
		for _, condition := range q.Conditions {
			if condition.Operand1 == "time" {
				qTime = append(qTime, gtime.New(condition.Operand2).Add(8*time.Hour))
			}
		}
		if len(qTime) != 2 {
			err = fmt.Errorf("not define date range, do not allow get-all-data. q:%+v", q)
		}
		step := q.GetGroupSetpTime()
		for qTime[0].Add(8*time.Hour).Unix() <= qTime[1].Add(8*time.Hour).Unix() {
			seriesDate = append(seriesDate, qTime[0])
			qTime[0] = qTime[0].Add(step)
		}
	}
	if len(seriesDate) == 0 {
		err = fmt.Errorf("not define date range, do not allow get-all-data. q:%+v", q)
	}
	return
}
