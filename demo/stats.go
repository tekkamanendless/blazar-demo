package demo

import (
	"fmt"
	"slices"
	"strings"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type demoStats struct {
	app.Compo

	IStatMap map[string]any
}

func Stats() *demoStats {
	return &demoStats{
		IStatMap: make(map[string]any),
	}
}

func (c *demoStats) Values(statMap map[string]any) *demoStats {
	c.IStatMap = statMap
	return c
}

func (c *demoStats) Render() app.UI {
	type Row struct {
		Name  string
		Value any
	}

	var rows []Row
	for name, value := range c.IStatMap {
		rows = append(rows, Row{Name: name, Value: value})
	}
	slices.SortFunc(rows, func(a, b Row) int {
		return strings.Compare(a.Name, b.Name)
	})

	return blazar.Table[Row]().
		Interactive(false).
		Columns(
			[]blazar.TableColumn[Row]{
				{
					Name: "Name",
					Value: func(row Row) any {
						return app.Code().Text(row.Name)
					},
				},
				{
					Name: "Value",
					Value: func(row Row) any {
						switch v := row.Value.(type) {
						case bool:
							return app.Span().
								Style("border-radius", "0.5em").
								Style("padding-left", "0.5em").
								Style("padding-right", "0.5em").
								Style("background-color", func() string {
									if v {
										return "#99d599"
									}
									return "#d59999"
								}()).
								Text(fmt.Sprintf("%t", v))
						case int, int8, int16, int32, int64:
							return app.Span().
								Style("color", "#0000d5").
								Text(fmt.Sprintf("%d", v))
						case uint, uint8, uint16, uint32, uint64:
							return app.Span().
								Style("color", "#d500d5").
								Text(fmt.Sprintf("%d", v))
						case float32, float64:
							return app.Span().
								Style("color", "#d5d500").
								Text(fmt.Sprintf("%f", v))
						}
						return row.Value
					},
				},
			},
		).
		Rows(rows)
}
