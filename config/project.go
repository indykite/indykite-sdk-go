// Copyright (c) 2026 IndyKite
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package config

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/indykite/indykite-sdk-go/transport"
)

const pathProjects = "/configs/v1/projects"

// IKG schema versions of a project (Project.IkgSchemaVersion). The version is
// fixed at creation and decides which node identity fields a
// TokenIntrospectConfig needs.
const (
	// IkgSchemaVersionV1 is the default when CreateProject.IkgSchemaVersion is
	// empty: nodes are identified by type and external_id.
	IkgSchemaVersionV1 = "v1"
	// IkgSchemaVersionV2 identifies nodes by label and an id property. The
	// platform defines it but refuses it on create (422) until it is
	// supported; every project is v1 until then.
	IkgSchemaVersionV2 = "v2"
)

// IKG statuses (Project.IkgStatus) that decide how to read Project.Error. The
// platform reports other statuses too (PENDING while a new project is set up,
// PAUSED, INVALID); these are the two the error depends on.
const (
	// ProjectIkgStatusActive is a project with a working IKG.
	ProjectIkgStatusActive = "ACTIVE"
	// ProjectIkgStatusFailed is a project whose IKG could not be set up.
	ProjectIkgStatusFailed = "FAILED"
)

// Codes of a ProjectError. A code never changes its meaning; the platform may
// add new ones, so treat any other code (0 included) as a generic failure and
// show Message.
const (
	// ProjectErrorSetupFailed: unable to finish the database setup.
	ProjectErrorSetupFailed uint32 = 1
	// ProjectErrorConnectionFailed: unable to connect to the database.
	ProjectErrorConnectionFailed uint32 = 2
	// ProjectErrorDatabaseInUse: the database is already linked to another project.
	ProjectErrorDatabaseInUse uint32 = 3
	// ProjectErrorDatabaseNotFound: the database does not exist.
	ProjectErrorDatabaseNotFound uint32 = 4
	// ProjectErrorRequirementsNotMet: the database does not meet the minimum requirements.
	ProjectErrorRequirementsNotMet uint32 = 5
	// ProjectErrorCreateFailed: unable to create the database.
	ProjectErrorCreateFailed uint32 = 6
	// ProjectErrorSetupTimedOut: the database took too long to become ready.
	ProjectErrorSetupTimedOut uint32 = 7
)

// ProjectError is the reason why a project failed to be set up or updated.
type ProjectError struct {
	// Message describes the error to the user.
	Message string `json:"message"`
	// Code identifies the error; see the ProjectError* constants.
	Code uint32 `json:"code"`
}

// Project is an organization-scoped project (formerly application space).
// DBConnection is passed through as raw JSON; see the platform API reference.
type Project struct {
	Error *ProjectError `json:"error,omitempty"`
	Metadata
	Region           string `json:"region,omitempty"`
	IkgSize          string `json:"ikg_size,omitempty"`
	IkgStatus        string `json:"ikg_status,omitempty"`
	IkgSchemaVersion string `json:"ikg_schema_version,omitempty"`
	ReplicaRegion    string `json:"replica_region,omitempty"`
	Versioned
	DBConnection json.RawMessage `json:"db_connection,omitempty"`
}

// CreateProject is the body to create a project.
//
// IkgSchemaVersion is fixed at creation; empty means IkgSchemaVersionV1.
// IkgSchemaVersionV2 is refused until the platform supports it.
type CreateProject struct {
	OrganizationID   string          `json:"organization_id"`
	Name             string          `json:"name"`
	DisplayName      string          `json:"display_name,omitempty"`
	Description      string          `json:"description,omitempty"`
	Region           string          `json:"region"`
	IkgSize          string          `json:"ikg_size,omitempty"`
	IkgSchemaVersion string          `json:"ikg_schema_version,omitempty"`
	ReplicaRegion    string          `json:"replica_region,omitempty"`
	DBConnection     json.RawMessage `json:"db_connection,omitempty"`
}

// UpdateProject is the body to update a project. The IKG schema version cannot
// be changed after creation.
type UpdateProject struct {
	DisplayName  *string         `json:"display_name,omitempty"`
	Description  *string         `json:"description,omitempty"`
	DBConnection json.RawMessage `json:"db_connection,omitempty"`
}

// ProjectAPI is the /configs/v1/projects sub-API.
type ProjectAPI struct {
	t *transport.Client
}

// List returns the projects in an organization. Without WithFullFetch only the
// Metadata of each project is populated; Region, IkgSize, IkgSchemaVersion and
// the other project fields need the full fetch. Use it as well when you need
// Error: only the full fetch is sure to return it.
func (a *ProjectAPI) List(ctx context.Context, orgID string, opts ...ListOption) ([]Project, error) {
	return listResource[Project](ctx, a.t, pathProjects, orgListQuery(orgID, opts))
}

// Create creates a project.
func (a *ProjectAPI) Create(ctx context.Context, req *CreateProject) (*WriteResult, error) {
	return write(ctx, a.t, http.MethodPost, pathProjects, req)
}

// Read fetches one project by gid or name (names resolve within the caller's organization).
func (a *ProjectAPI) Read(ctx context.Context, id string, opts ...ReadOption) (*Project, error) {
	return readResource[Project](ctx, a.t, pathProjects, id, readOptsQuery(opts))
}

// Update updates a project, optionally guarded by an ETag.
func (a *ProjectAPI) Update(ctx context.Context, id, etag string, req *UpdateProject) (*WriteResult, error) {
	return write(ctx, a.t, http.MethodPut, resourcePath(pathProjects, id), req, ifMatch(etag)...)
}

// Delete deletes a project, optionally guarded by an ETag.
func (a *ProjectAPI) Delete(ctx context.Context, id, etag string) error {
	return deleteResource(ctx, a.t, pathProjects, id, etag)
}
