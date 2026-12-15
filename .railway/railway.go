package main

import "github.com/railwayapp/railway-go-sdk"

// Railway is the lessorg project: one service and the volume that holds the org files.
// A volume attaches to a single instance, so this service stays at one replica.
func Railway() railway.Project {
	wiki := railway.Volume("wiki", map[string]any{
		"sizeMB": 1024,
	})
	app := railway.ServiceNamed("lessorg", railway.ServiceConfig{
		"source": railway.Github("erickgonzalesdev/lessorg", map[string]any{
			"branch": "main",
		}),
		"healthcheck":        "/up",
		"healthcheckTimeout": 30,
		"replicas":           1,
		"deploy": map[string]any{
			"restartPolicyType":       "ON_FAILURE",
			"restartPolicyMaxRetries": 5,
		},
		"volumeMounts": map[string]any{
			"/data": wiki,
		},
	})
	return railway.ProjectNamed("lessorg", []any{app, wiki})
}
