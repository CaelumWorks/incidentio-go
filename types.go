package incidentio

// BindingValue represents a literal or reference value used in templates.
// Changed fields to pointers (*string) to allow distinguishing between "missing" (nil)
// and "empty string" (""). This allows serializing {"literal": ""} correctly.
type BindingValue struct {
	Label     *string `json:"label,omitempty"`
	Literal   *string `json:"literal,omitempty"`
	Reference *string `json:"reference,omitempty"`
}

// Binding represents a single or array of binding values.
type Binding struct {
	ArrayValue []BindingValue `json:"array_value,omitempty"` // Optional array of values
	Value      *BindingValue  `json:"value,omitempty"`       // Optional single value
}

// Attribute represents a template attribute.
type Attribute struct {
	AlertAttributeID string  `json:"alert_attribute_id"`
	Binding          Binding `json:"binding"`
}

// ExpressionResult holds the outcome of an expression.
type ExpressionResult struct {
	ArrayValue []BindingValue `json:"array_value,omitempty"` // Optional array of results
	Value      *BindingValue  `json:"value,omitempty"`       // Optional value for single results
}

// ElseBranch defines the result if no other conditions in an expression match.
type ElseBranch struct {
	Result ExpressionResult `json:"result"`
}

// ConditionOperation defines a simple operation in a condition.
type ConditionOperation struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// ParamBinding is a parameter binding for a condition.
type ParamBinding struct {
	ArrayValue []BindingValue `json:"array_value"`
	Value      *BindingValue  `json:"value"`
}

// Subject defines the subject of a condition.
type Subject struct {
	Label     string `json:"label"`
	Reference string `json:"reference"`
}

// Condition is a single condition within a group.
type Condition struct {
	Operation     ConditionOperation `json:"operation"`
	ParamBindings []ParamBinding     `json:"param_bindings"`
	Subject       Subject            `json:"subject"`
}

// ConditionGroup is a list of conditions.
type ConditionGroup struct {
	Conditions []Condition `json:"conditions"`
}

// Branch is a conditional branch in an operation.
type Branch struct {
	ConditionGroups []ConditionGroup `json:"condition_groups"`
	Result          ExpressionResult `json:"result"`
}

// Returns describes the data type returned by an operation.
type Returns struct {
	Array bool   `json:"array"`
	Type  string `json:"type"`
}

// Branches holds a set of conditional branches.
type Branches struct {
	Branches []Branch `json:"branches"`
	Returns  Returns  `json:"returns"`
}

// Parse defines a parse operation.
type Parse struct {
	Returns Returns `json:"returns"`
	Source  string  `json:"source"`
}

// Navigate defines a navigation operation.
type Navigate struct {
	Reference      string `json:"reference"`
	ReferenceLabel string `json:"reference_label,omitempty"`
}

// Operation is a single operation within an expression.
type Operation struct {
	Branches      *Branches `json:"branches,omitempty"`
	Filter        *Branches `json:"filter,omitempty"`
	Navigate      *Navigate `json:"navigate,omitempty"`
	OperationType string    `json:"operation_type"`
	Parse         *Parse    `json:"parse,omitempty"`
	// Changed to pointer to hide it when not populated (matches unparsed.json)
	Returns *Returns `json:"returns,omitempty"`
}

// Expression is a template expression to derive values.
type Expression struct {
	ElseBranch *ElseBranch `json:"else_branch,omitempty"`
	Label      string      `json:"label"`
	Operations []Operation `json:"operations"`
	Reference  string      `json:"reference"`
	// Changed to pointer to hide it when not populated (matches unparsed.json)
	Returns       *Returns `json:"returns,omitempty"`
	RootReference string   `json:"root_reference"`
}

// Template defines the structure for creating incidents from alerts.
type Template struct {
	Attributes  []Attribute   `json:"attributes"`
	Description *BindingValue `json:"description"`
	Expressions []Expression  `json:"expressions"`
	IsPrivate   bool          `json:"is_private"`
	Title       *BindingValue `json:"title"`
}

// EmailOptions holds email-specific settings for an alert source.
type EmailOptions struct {
	EmailAddress string `json:"email_address"`
}

// JiraOptions holds Jira-specific settings for an alert source.
type JiraOptions struct {
	ProjectIDs []string `json:"project_ids"`
}

// AlertSource represents an incident.io alert source.
type AlertSource struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	SourceType   string        `json:"source_type"`
	SecretToken  string        `json:"secret_token"` // Note: often write-only
	EmailOptions *EmailOptions `json:"email_options,omitempty"`
	JiraOptions  *JiraOptions  `json:"jira_options,omitempty"`
	Template     *Template     `json:"template"`
}

// ListAlertSourcesResponse is the response from the ListAlertSources call.
type ListAlertSourcesResponse struct {
	AlertSources []AlertSource `json:"alert_sources"`
}

// GetAlertSourceResponse is the response from the GetAlertSource call.
type GetAlertSourceResponse struct {
	AlertSource AlertSource `json:"alert_source"`
}

// CreateAlertSourceRequest represents the request to create an alert source.
type CreateAlertSourceRequest struct {
	Name         string        `json:"name"`
	SourceType   string        `json:"source_type"`
	EmailOptions *EmailOptions `json:"email_options,omitempty"`
	JiraOptions  *JiraOptions  `json:"jira_options,omitempty"`
	Template     *Template     `json:"template"`
}

// CreateAlertSourceResponse is the response from the CreateAlertSource call.
type CreateAlertSourceResponse struct {
	AlertSource AlertSource `json:"alert_source"`
}

// UpdateAlertSourceRequest represents the request to update an alert source.
type UpdateAlertSourceRequest struct {
	Name         string        `json:"name"`
	SourceType   string        `json:"source_type"`
	EmailOptions *EmailOptions `json:"email_options,omitempty"`
	JiraOptions  *JiraOptions  `json:"jira_options,omitempty"`
	Template     *Template     `json:"template"`
}

// UpdateAlertSourceResponse is the response from the UpdateAlertSource call.
type UpdateAlertSourceResponse struct {
	AlertSource AlertSource `json:"alert_source"`
}
