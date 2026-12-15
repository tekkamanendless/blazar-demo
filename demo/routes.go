package demo

import (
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
			},
		},
	}
}
