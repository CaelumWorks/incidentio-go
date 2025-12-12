package main

import (
	"context"
	"fmt"
	"log"
	"os"

	incidentio "github.com/CaelumWorks/incidentio-go"
	"github.com/CaelumWorks/incidentio-go/utils" // Importing the new utils package
)

func main() {
	apiKey := os.Getenv("INCIDENTIO_API_KEY")
	if apiKey == "" {
		log.Fatal("INCIDENTIO_API_KEY environment variable not set")
	}

	// Get the ID of the alert source to update from an environment variable.
	alertSourceID := os.Getenv("ALERT_SOURCE_ID")
	if alertSourceID == "" {
		log.Fatal("ALERT_SOURCE_ID environment variable not set")
	}

	client := incidentio.NewClient(apiKey)

	fmt.Printf("Updating complex alert source with ID: %s\n", alertSourceID)

	// To update a field, you need to provide a pointer to the new value.
	newName := "[UPDATED] Ops :: Local"
	newTitleLiteral := `{"content":[{"content":[{"attrs":{"label":"Payload → summary","missing":false,"name":"summary"},"type":"varSpec"}],"type":"paragraph"}],"type":"doc"}`

	// This request will update only the Name and the Template.
	// Other fields of the alert source will remain unchanged.
	updateReq := incidentio.UpdateAlertSourceRequest{
		Name:       newName,
		SourceType: "alertmanager",
		Template: &incidentio.Template{
			// The title and description are complex JSON strings, as expected by the API.
			Title: &incidentio.BindingValue{
				Literal: utils.StringPtr(newTitleLiteral),
				Label:   utils.StringPtr("MISSING"),
			},
			Description: &incidentio.BindingValue{
				Literal: utils.StringPtr(`{"content":[{"content":[{"attrs":{"label":"Payload → Description","missing":false,"name":"description"},"type":"varSpec"}],"type":"paragraph"}],"type":"doc"}`),
				Label:   utils.StringPtr("MISSING"),
			},
			// The expressions array defines how to parse and transform data.
			Expressions: []incidentio.Expression{
				{
					Label:         "labels",
					Reference:     "62d34fe8",
					Returns:       &incidentio.Returns{Type: "String", Array: true},
					RootReference: "payload",
					Operations: []incidentio.Operation{
						{
							OperationType: "parse",
							Returns:       &incidentio.Returns{Type: "String", Array: true},
							Parse: &incidentio.Parse{
								Source:  "var arr = []; for (var key in $.commonLabels) { arr.push(key + \": \" + $.commonLabels[key]) }; arr",
								Returns: incidentio.Returns{Type: "String", Array: true},
							},
						},
					},
					// Example of handling empty strings with pointers if needed:
					// ElseBranch: &incidentio.ElseBranch{Result: incidentio.ExpressionResult{ArrayValue: []incidentio.BindingValue{{Literal: utils.StringPtr(""), Label: utils.StringPtr("")}}}},
				},
				{
					Label:         "Engineering Area",
					Reference:     "7024d529",
					Returns:       &incidentio.Returns{Type: "CatalogEntry[\"01JHQH2JT026HXCC1B375KCQE1\"]"},
					RootReference: "payload",
					Operations: []incidentio.Operation{
						{
							OperationType: "parse",
							Returns:       &incidentio.Returns{Type: "CatalogEntry[\"01JF83M525JM27Y3AVQN832Z74\"]"},
							Parse:         &incidentio.Parse{Source: "$.commonLabels.team", Returns: incidentio.Returns{Type: "CatalogEntry[\"01JF83M525JM27Y3AVQN832Z74\"]"}},
						},
						{
							OperationType: "navigate",
							Returns:       &incidentio.Returns{Type: "CatalogEntry[\"01JHQH2JT026HXCC1B375KCQE1\"]"},
							Navigate:      &incidentio.Navigate{Reference: "catalog_attribute[\"01JHQH6S7DY76SWWZEGXTQYHST\"]", ReferenceLabel: "Area"},
						},
					},
				},
				{
					Label:         "Environment",
					Reference:     "0723c34a",
					Returns:       &incidentio.Returns{Type: "CatalogEntry[\"01JS98Y7S713D5D3ZT8WJKGXCN\"]"},
					RootReference: "payload",
					Operations:    []incidentio.Operation{{OperationType: "parse", Returns: &incidentio.Returns{Type: "CatalogEntry[\"01JS98Y7S713D5D3ZT8WJKGXCN\"]"}, Parse: &incidentio.Parse{Source: "$.commonLabels.environment", Returns: incidentio.Returns{Type: "CatalogEntry[\"01JS98Y7S713D5D3ZT8WJKGXCN\"]"}}}},
				},
				{
					Label:         "Runbook",
					Reference:     "1dfa3720",
					Returns:       &incidentio.Returns{Type: "String"},
					RootReference: "payload",
					Operations:    []incidentio.Operation{{OperationType: "parse", Returns: &incidentio.Returns{Type: "String"}, Parse: &incidentio.Parse{Source: "$.commonLabels.runbook", Returns: incidentio.Returns{Type: "String"}}}},
				},
				{
					Label:         "Team",
					Reference:     "932dace3",
					Returns:       &incidentio.Returns{Type: "CatalogEntry[\"01JF83M525JM27Y3AVQN832Z74\"]"},
					RootReference: "payload",
					Operations:    []incidentio.Operation{{OperationType: "parse", Returns: &incidentio.Returns{Type: "CatalogEntry[\"01JF83M525JM27Y3AVQN832Z74\"]"}, Parse: &incidentio.Parse{Source: "$.commonLabels.team", Returns: incidentio.Returns{Type: "CatalogEntry[\"01JF83M525JM27Y3AVQN832Z74\"]"}}}},
				},
				{
					Label:         "Service",
					Reference:     "ade35c3a",
					Returns:       &incidentio.Returns{Type: "CatalogEntry[\"01JF83PN12B0JAMZT84F79M2HS\"]"},
					RootReference: "payload",
					Operations:    []incidentio.Operation{{OperationType: "parse", Returns: &incidentio.Returns{Type: "CatalogEntry[\"01JF83PN12B0JAMZT84F79M2HS\"]"}, Parse: &incidentio.Parse{Source: "$.commonLabels.service", Returns: incidentio.Returns{Type: "CatalogEntry[\"01JF83PN12B0JAMZT84F79M2HS\"]"}}}},
				},
				{
					Label:         "Priority",
					Reference:     "ebf0d458",
					Returns:       &incidentio.Returns{Type: "CatalogEntry[\"AlertPriority\"]"},
					RootReference: "payload",
					Operations:    []incidentio.Operation{{OperationType: "parse", Returns: &incidentio.Returns{Type: "CatalogEntry[\"AlertPriority\"]"}, Parse: &incidentio.Parse{Source: "$.commonLabels.severity + '-non-prod'", Returns: incidentio.Returns{Type: "CatalogEntry[\"AlertPriority\"]"}}}},
					ElseBranch:    &incidentio.ElseBranch{Result: incidentio.ExpressionResult{Value: &incidentio.BindingValue{Literal: utils.StringPtr("01JX08N2BK7HKZT4W2C09A9FZ0"), Label: utils.StringPtr("Warning (non-prod)")}}},
				},
			},
			// The attributes array binds the results of expressions to incident attributes.
			Attributes: []incidentio.Attribute{
				{AlertAttributeID: "01JKB2YX8C3QM8Y3KFYEW8TBXE", Binding: incidentio.Binding{Value: &incidentio.BindingValue{Reference: utils.StringPtr("expressions[\"ebf0d458\"]"), Label: utils.StringPtr("Priority")}}},
				{AlertAttributeID: "01JF83M5A9QC7HRNZ1PJEA2TG1", Binding: incidentio.Binding{Value: &incidentio.BindingValue{Reference: utils.StringPtr("expressions[\"932dace3\"]"), Label: utils.StringPtr("Team")}}},
				{AlertAttributeID: "01JF83PN6WQNBEW5T5N2CKH29M", Binding: incidentio.Binding{Value: &incidentio.BindingValue{Reference: utils.StringPtr("expressions[\"ade35c3a\"]"), Label: utils.StringPtr("Service")}}},
				{AlertAttributeID: "01JJ32EBMPZH8DT4M128YVBS95", Binding: incidentio.Binding{Value: &incidentio.BindingValue{Reference: utils.StringPtr("expressions[\"7024d529\"]"), Label: utils.StringPtr("Engineering Area")}}},
				{AlertAttributeID: "43041bc8", Binding: incidentio.Binding{Value: &incidentio.BindingValue{Reference: utils.StringPtr("expressions[\"1dfa3720\"]"), Label: utils.StringPtr("Runbook")}}},
				{AlertAttributeID: "01JS9AP8EM0JK05CR6CTNNA3SZ", Binding: incidentio.Binding{Value: &incidentio.BindingValue{Reference: utils.StringPtr("expressions[\"0723c34a\"]"), Label: utils.StringPtr("Environment")}}},
				{AlertAttributeID: "2f824275", Binding: incidentio.Binding{ArrayValue: []incidentio.BindingValue{{Reference: utils.StringPtr("expressions[\"62d34fe8\"]"), Label: utils.StringPtr("labels")}}}},
			},
		},
	}

	resp, err := client.AlertSource.Update(context.Background(), alertSourceID, updateReq)
	if err != nil {
		if apiErr, ok := err.(*incidentio.APIError); ok {
			log.Fatalf("API Error updating alert source: StatusCode=%d, Body=%s", apiErr.StatusCode, string(apiErr.Body))
		}
		log.Fatalf("Error updating alert source: %v", err)
	}

	fmt.Printf("Successfully updated complex alert source:\n")
	fmt.Printf("- ID: %s\n- Name: %s\n", resp.AlertSource.ID, resp.AlertSource.Name)
}
