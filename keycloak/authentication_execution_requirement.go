package keycloak

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
)

// The functions in this file work on executions and subflows that already exist, such as those of the built-in flows.
// They only use PUT /realms/${realmId}/authentication/flows/${flowAlias}/executions, which Keycloak allows for built-in
// flows, and which leaves the flow itself (e.g. its builtIn flag) alone.

// listDirectAuthenticationExecutions leaves out the executions of nested subflows, which Keycloak lists as well.
func (keycloakClient *KeycloakClient) listDirectAuthenticationExecutions(ctx context.Context, realmId, parentFlowAlias string) (AuthenticationExecutionList, error) {
	executions, err := keycloakClient.ListAuthenticationExecutions(ctx, realmId, parentFlowAlias)
	if err != nil {
		return nil, err
	}

	var directExecutions AuthenticationExecutionList
	for _, execution := range executions {
		if execution.Level == 0 {
			execution.RealmId = realmId
			execution.ParentFlowAlias = parentFlowAlias
			directExecutions = append(directExecutions, execution)
		}
	}

	return directExecutions, nil
}

// GetAuthenticationExecutionInfo returns the execution or subflow with the given execution id, if it is directly in the parent flow.
func (keycloakClient *KeycloakClient) GetAuthenticationExecutionInfo(ctx context.Context, realmId, parentFlowAlias, id string) (*AuthenticationExecutionInfo, error) {
	executions, err := keycloakClient.listDirectAuthenticationExecutions(ctx, realmId, parentFlowAlias)
	if err != nil {
		return nil, err
	}

	for _, execution := range executions {
		if execution.Id == id {
			return execution, nil
		}
	}

	return nil, &ApiError{
		Code:    http.StatusNotFound,
		Message: fmt.Sprintf("no execution with id %s found in authentication flow %q of realm %s", id, parentFlowAlias, realmId),
	}
}

// GetAuthenticationExecutionInfoFromSubFlowAlias finds the subflow with the given alias directly in the parent flow.
func (keycloakClient *KeycloakClient) GetAuthenticationExecutionInfoFromSubFlowAlias(ctx context.Context, realmId, parentFlowAlias, subFlowAlias string) (*AuthenticationExecutionInfo, error) {
	return keycloakClient.getAuthenticationExecutionInfoFromName(ctx, realmId, parentFlowAlias, authenticationExecutionName(true, subFlowAlias))
}

// GetAuthenticationExecutionInfoFromAuthenticator finds the execution with the given authenticator directly in the parent flow.
func (keycloakClient *KeycloakClient) GetAuthenticationExecutionInfoFromAuthenticator(ctx context.Context, realmId, parentFlowAlias, authenticator string) (*AuthenticationExecutionInfo, error) {
	return keycloakClient.getAuthenticationExecutionInfoFromName(ctx, realmId, parentFlowAlias, authenticationExecutionName(false, authenticator))
}

func (keycloakClient *KeycloakClient) getAuthenticationExecutionInfoFromName(ctx context.Context, realmId, parentFlowAlias, name string) (*AuthenticationExecutionInfo, error) {
	executions, err := keycloakClient.listDirectAuthenticationExecutions(ctx, realmId, parentFlowAlias)
	if err != nil {
		return nil, err
	}

	var matches AuthenticationExecutionList
	var names []string
	for _, execution := range executions {
		executionName := execution.name()
		if executionName == name {
			matches = append(matches, execution)
		}
		names = append(names, executionName)
	}

	if len(matches) != 1 {
		return nil, fmt.Errorf("found %d executions matching %s in authentication flow %q of realm %s (expected exactly 1). The flow contains: %s", len(matches), name, parentFlowAlias, realmId, strings.Join(names, ", "))
	}

	return matches[0], nil
}

func (execution *AuthenticationExecutionInfo) name() string {
	if execution.AuthenticationFlow {
		return authenticationExecutionName(true, execution.DisplayName)
	}
	return authenticationExecutionName(false, execution.ProviderId)
}

func authenticationExecutionName(isSubFlow bool, name string) string {
	if isSubFlow {
		return fmt.Sprintf("subflow %q", name)
	}
	return fmt.Sprintf("authenticator %q", name)
}

// ValidateRequirement checks that the execution or subflow supports the requirement. Keycloak reports which ones it supports, but stores
// any other requirement as well.
func (execution *AuthenticationExecutionInfo) ValidateRequirement(requirement string) error {
	if len(execution.RequirementChoices) == 0 || slices.Contains(execution.RequirementChoices, requirement) {
		return nil
	}

	return fmt.Errorf("%s in authentication flow %q of realm %s does not support the requirement %s. Supported: %s", execution.name(), execution.ParentFlowAlias, execution.RealmId, requirement, strings.Join(execution.RequirementChoices, ", "))
}

// UpdateAuthenticationExecutionInfoRequirement changes the requirement of an existing execution or subflow and nothing else.
func (keycloakClient *KeycloakClient) UpdateAuthenticationExecutionInfoRequirement(ctx context.Context, execution *AuthenticationExecutionInfo, requirement string) error {
	return keycloakClient.UpdateAuthenticationExecutionRequirement(ctx, &authenticationExecutionRequirementUpdate{
		RealmId:         execution.RealmId,
		ParentFlowAlias: execution.ParentFlowAlias,
		Id:              execution.Id,
		Requirement:     requirement,
		Priority:        execution.Priority, // Keycloak resets the priority to 0 if it isn't sent
	})
}
