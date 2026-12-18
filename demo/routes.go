package demo

import (
	"log/slog"
	"time"

	"github.com/go-app-blazar/router"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

func Routes() []router.Route {
	return []router.Route{
		{
			Path: "/",
			Layout: func() router.Layout {
				return &Layout{}
			},
			Children: []router.Route{
				{
					Path: "/",
					Component: func() app.Composer {
						return &IndexPage{}
					},
				},
				{
					Path: "/login-1",
					Component: func() app.Composer {
						return &Login1Page{}
					},
				},
				{
					Path: "/login-2",
					Component: func() app.Composer {
						return &Login2Page{}
					},
				},
				{
					Path: "/login-3",
					Component: func() app.Composer {
						return &Login3Page{}
					},
				},
				{
					Path: "/login-4",
					Component: func() app.Composer {
						return &Login4Page{}
					},
				},
				{
					Path: "/login-5",
					Component: func() app.Composer {
						return &Login5Page{}
					},
				},
				{
					Path: "/sort-1",
					Component: func() app.Composer {
						return &Sort1Page{}
					},
				},
				{
					Path: "/sort-2",
					Component: func() app.Composer {
						return &Sort2Page{}
					},
				},
				{
					Path: "/sort-3",
					Component: func() app.Composer {
						return &Sort3Page{}
					},
				},
				{
					Path: "/sort-4",
					Component: func() app.Composer {
						return &Sort4Page{}
					},
				},
				{
					Path: "/sort-5",
					Component: func() app.Composer {
						return &Sort5Page{}
					},
				},
				{
					Path: "/sort-6",
					Component: func() app.Composer {
						return &Sort6Page{}
					},
				},
				{
					Path: "/sort-7",
					Component: func() app.Composer {
						return &Sort7Page{}
					},
				},
				{
					Path: "/sublayout",
					Layout: func() router.Layout {
						return &Sublayout{}
					},
					Children: []router.Route{
						{
							Path: "/",
							Component: func() app.Composer {
								return &SublayoutIndexPage{}
							},
						},
						{
							Path: "/items",
							Component: func() app.Composer {
								return &SublayoutItemsPage{}
							},
						},
						{
							Path: "/items/:item_id",
							PathVariables: func(ctx app.Context, variables map[string]string) {
								slog.InfoContext(ctx.Context, "(routing) /items/:item_id: PathVariables start.", "variables", variables)

								// Simulate an HTTP request.
								{
									time.Sleep(3 * time.Second)
									itemNameMap := map[string]string{
										"1": "Item 1",
										"2": "Item 2",
									}
									itemName := itemNameMap[variables["item_id"]]
									variables["item_name"] = itemName
								}

								slog.InfoContext(ctx.Context, "(routing) /items/:item_id: PathVariables end.", "variables", variables)
							},
							Component: func() app.Composer {
								return &SublayoutItemIDPage{}
							},
						},
					},
				},
				{
					Path: "/#!/sublayout",
					Layout: func() router.Layout {
						return &Sublayout{}
					},
					Children: []router.Route{
						{
							Path: "/",
							Component: func() app.Composer {
								return &Sublayout2IndexPage{}
							},
						},
						{
							Path: "/items",
							Component: func() app.Composer {
								return &Sublayout2ItemsPage{}
							},
						},
						{
							Path: "/items/:item_id",
							PathVariables: func(ctx app.Context, variables map[string]string) {
								slog.InfoContext(ctx.Context, "(routing) /items/:item_id: PathVariables start.", "variables", variables)

								// Simulate an HTTP request.
								{
									time.Sleep(3 * time.Second)
									itemNameMap := map[string]string{
										"1": "Item 1",
										"2": "Item 2",
									}
									itemName := itemNameMap[variables["item_id"]]
									variables["item_name"] = itemName
								}

								slog.InfoContext(ctx.Context, "(routing) /items/:item_id: PathVariables end.", "variables", variables)
							},
							Component: func() app.Composer {
								return &Sublayout2ItemIDPage{}
							},
						},
					},
				},
			},
		},
	}
}
