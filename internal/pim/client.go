package pim

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2"
	"github.com/google/uuid"
)

// EligibleRole represents a role the user is eligible to activate.
type EligibleRole struct {
	RoleName           string
	RoleDefinitionID   string
	Scope              string
	EligibilityID      string // The eligibility schedule ID, needed for activation
	StartTime          *time.Time
	EndTime            *time.Time
}

// ActiveAssignment represents a currently active PIM role assignment.
type ActiveAssignment struct {
	RoleName         string
	RoleDefinitionID string
	Scope            string
	StartTime        *time.Time
	EndTime          *time.Time
	AssignmentType   string // "Activated" or "Assigned"
}

// ActivateParams contains the parameters for activating a role.
type ActivateParams struct {
	RoleDefinitionID  string
	EligibilityID     string
	PrincipalID       string
	Justification     string
	Duration          string // ISO 8601 duration, e.g. "PT8H"
}

// DeactivateParams contains the parameters for deactivating a role.
type DeactivateParams struct {
	RoleDefinitionID string
	PrincipalID      string
}

// ActivationResult contains the result of an activation request.
type ActivationResult struct {
	Status        string
	RoleName      string
	Scope         string
	StartTime     *time.Time
	EndTime       *time.Time
	Justification string
}

// Client wraps the Azure PIM SDK clients.
type Client struct {
	cred                    azcore.TokenCredential
	eligibilityInstances    *armauthorization.RoleEligibilityScheduleInstancesClient
	assignmentRequests      *armauthorization.RoleAssignmentScheduleRequestsClient
	assignmentInstances     *armauthorization.RoleAssignmentScheduleInstancesClient
	roleDefinitions         *armauthorization.RoleDefinitionsClient
	roleDefCache            map[string]string // roleDefinitionID -> displayName
}

// NewClient creates a new PIM client with the given credential.
func NewClient(cred azcore.TokenCredential) (*Client, error) {
	eligibilityInstances, err := armauthorization.NewRoleEligibilityScheduleInstancesClient(cred, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create eligibility instances client: %w", err)
	}

	assignmentRequests, err := armauthorization.NewRoleAssignmentScheduleRequestsClient(cred, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create assignment requests client: %w", err)
	}

	assignmentInstances, err := armauthorization.NewRoleAssignmentScheduleInstancesClient(cred, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create assignment instances client: %w", err)
	}

	roleDefinitions, err := armauthorization.NewRoleDefinitionsClient(cred, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create role definitions client: %w", err)
	}

	return &Client{
		cred:                 cred,
		eligibilityInstances: eligibilityInstances,
		assignmentRequests:   assignmentRequests,
		assignmentInstances:  assignmentInstances,
		roleDefinitions:      roleDefinitions,
		roleDefCache:         make(map[string]string),
	}, nil
}

// resolveRoleName resolves a role definition ID to a human-readable display name.
func (c *Client) resolveRoleName(ctx context.Context, roleDefinitionID string) string {
	if name, ok := c.roleDefCache[roleDefinitionID]; ok {
		return name
	}

	resp, err := c.roleDefinitions.GetByID(ctx, roleDefinitionID, nil)
	if err != nil {
		// Fall back to the last segment of the ID
		parts := strings.Split(roleDefinitionID, "/")
		return parts[len(parts)-1]
	}

	name := ""
	if resp.Properties != nil && resp.Properties.RoleName != nil {
		name = *resp.Properties.RoleName
	} else {
		parts := strings.Split(roleDefinitionID, "/")
		name = parts[len(parts)-1]
	}

	c.roleDefCache[roleDefinitionID] = name
	return name
}

// shortenScope returns a human-friendly shortened scope string.
func shortenScope(scope string) string {
	// /subscriptions/{id}/resourceGroups/{name} -> sub:{id_short}/rg:{name}
	parts := strings.Split(scope, "/")
	result := []string{}
	for i := 0; i < len(parts); i++ {
		switch parts[i] {
		case "subscriptions":
			if i+1 < len(parts) {
				id := parts[i+1]
				if len(id) > 8 {
					id = id[:8] + "..."
				}
				result = append(result, "sub:"+id)
				i++
			}
		case "resourceGroups":
			if i+1 < len(parts) {
				result = append(result, "rg:"+parts[i+1])
				i++
			}
		case "providers":
			// skip
		case "":
			// skip leading slash
		default:
			// Include resource type/name pairs
			if i+1 < len(parts) && i > 0 {
				// This might be a resource type
			}
		}
	}
	if len(result) == 0 {
		return scope
	}
	return strings.Join(result, "/")
}

// ListEligibleRoles lists all roles the given principal is eligible to activate at the given scope.
func (c *Client) ListEligibleRoles(ctx context.Context, scope string, principalID string) ([]EligibleRole, error) {
	filter := fmt.Sprintf("principalId eq '%s'", principalID)
	opts := &armauthorization.RoleEligibilityScheduleInstancesClientListForScopeOptions{
		Filter: &filter,
	}

	var roles []EligibleRole
	pager := c.eligibilityInstances.NewListForScopePager(scope, opts)
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to list eligible roles: %w", err)
		}
		for _, instance := range page.Value {
			if instance.Properties == nil {
				continue
			}
			props := instance.Properties

			roleDefID := ""
			if props.RoleDefinitionID != nil {
				roleDefID = *props.RoleDefinitionID
			}

			eligibilityID := ""
			if props.RoleEligibilityScheduleID != nil {
				eligibilityID = *props.RoleEligibilityScheduleID
			}

			roleScope := scope
			if props.Scope != nil {
				roleScope = *props.Scope
			}

			role := EligibleRole{
				RoleName:         c.resolveRoleName(ctx, roleDefID),
				RoleDefinitionID: roleDefID,
				Scope:            roleScope,
				EligibilityID:    eligibilityID,
				StartTime:        props.StartDateTime,
				EndTime:          props.EndDateTime,
			}
			roles = append(roles, role)
		}
	}

	return roles, nil
}

// ListActiveAssignments lists all currently active PIM role assignments for the given principal.
func (c *Client) ListActiveAssignments(ctx context.Context, scope string, principalID string) ([]ActiveAssignment, error) {
	filter := fmt.Sprintf("principalId eq '%s'", principalID)
	opts := &armauthorization.RoleAssignmentScheduleInstancesClientListForScopeOptions{
		Filter: &filter,
	}

	var assignments []ActiveAssignment
	pager := c.assignmentInstances.NewListForScopePager(scope, opts)
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to list active assignments: %w", err)
		}
		for _, instance := range page.Value {
			if instance.Properties == nil {
				continue
			}
			props := instance.Properties

			roleDefID := ""
			if props.RoleDefinitionID != nil {
				roleDefID = *props.RoleDefinitionID
			}

			assignmentScope := scope
			if props.Scope != nil {
				assignmentScope = *props.Scope
			}

			assignmentType := "Assigned"
			if props.AssignmentType != nil {
				assignmentType = string(*props.AssignmentType)
			}

			assignment := ActiveAssignment{
				RoleName:         c.resolveRoleName(ctx, roleDefID),
				RoleDefinitionID: roleDefID,
				Scope:            assignmentScope,
				StartTime:        props.StartDateTime,
				EndTime:          props.EndDateTime,
				AssignmentType:   assignmentType,
			}
			assignments = append(assignments, assignment)
		}
	}

	return assignments, nil
}

// ActivateRole activates an eligible role assignment.
func (c *Client) ActivateRole(ctx context.Context, scope string, params ActivateParams) (*ActivationResult, error) {
	requestName := uuid.New().String()

	request := armauthorization.RoleAssignmentScheduleRequest{
		Properties: &armauthorization.RoleAssignmentScheduleRequestProperties{
			PrincipalID:                     to.Ptr(params.PrincipalID),
			RoleDefinitionID:                to.Ptr(params.RoleDefinitionID),
			RequestType:                     to.Ptr(armauthorization.RequestTypeSelfActivate),
			LinkedRoleEligibilityScheduleID: to.Ptr(params.EligibilityID),
			Justification:                   to.Ptr(params.Justification),
			ScheduleInfo: &armauthorization.RoleAssignmentScheduleRequestPropertiesScheduleInfo{
				StartDateTime: to.Ptr(time.Now().UTC()),
				Expiration: &armauthorization.RoleAssignmentScheduleRequestPropertiesScheduleInfoExpiration{
					Type:     to.Ptr(armauthorization.TypeAfterDuration),
					Duration: to.Ptr(params.Duration),
				},
			},
		},
	}

	resp, err := c.assignmentRequests.Create(ctx, scope, requestName, request, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to activate role: %w", err)
	}

	result := &ActivationResult{
		RoleName: c.resolveRoleName(ctx, params.RoleDefinitionID),
		Scope:    scope,
	}

	if resp.Properties != nil {
		if resp.Properties.Status != nil {
			result.Status = string(*resp.Properties.Status)
		}
		if resp.Properties.ScheduleInfo != nil {
			result.StartTime = resp.Properties.ScheduleInfo.StartDateTime
		}
		if resp.Properties.Justification != nil {
			result.Justification = *resp.Properties.Justification
		}
	}

	return result, nil
}

// DeactivateRole deactivates an active role assignment.
func (c *Client) DeactivateRole(ctx context.Context, scope string, params DeactivateParams) error {
	requestName := uuid.New().String()

	request := armauthorization.RoleAssignmentScheduleRequest{
		Properties: &armauthorization.RoleAssignmentScheduleRequestProperties{
			PrincipalID:      to.Ptr(params.PrincipalID),
			RoleDefinitionID: to.Ptr(params.RoleDefinitionID),
			RequestType:      to.Ptr(armauthorization.RequestTypeSelfDeactivate),
		},
	}

	_, err := c.assignmentRequests.Create(ctx, scope, requestName, request, nil)
	if err != nil {
		return fmt.Errorf("failed to deactivate role: %w", err)
	}

	return nil
}

// FindEligibleRoleByName finds an eligible role by its display name (case-insensitive).
func FindEligibleRoleByName(roles []EligibleRole, name string) (*EligibleRole, error) {
	name = strings.ToLower(name)
	var matches []EligibleRole
	for _, r := range roles {
		if strings.ToLower(r.RoleName) == name {
			matches = append(matches, r)
		}
	}

	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("no eligible role found matching %q", name)
	case 1:
		return &matches[0], nil
	default:
		// Multiple matches at different scopes — list them
		scopes := make([]string, len(matches))
		for i, m := range matches {
			scopes[i] = shortenScope(m.Scope)
		}
		return nil, fmt.Errorf("multiple eligible roles found matching %q at scopes: %s\nUse --scope to specify which one", name, strings.Join(scopes, ", "))
	}
}

// FindActiveAssignmentByName finds an active assignment by its display name (case-insensitive).
func FindActiveAssignmentByName(assignments []ActiveAssignment, name string) (*ActiveAssignment, error) {
	name = strings.ToLower(name)
	var matches []ActiveAssignment
	for _, a := range assignments {
		if strings.ToLower(a.RoleName) == name {
			matches = append(matches, a)
		}
	}

	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("no active assignment found matching %q", name)
	case 1:
		return &matches[0], nil
	default:
		scopes := make([]string, len(matches))
		for i, m := range matches {
			scopes[i] = shortenScope(m.Scope)
		}
		return nil, fmt.Errorf("multiple active assignments found matching %q at scopes: %s\nUse --scope to specify which one", name, strings.Join(scopes, ", "))
	}
}
