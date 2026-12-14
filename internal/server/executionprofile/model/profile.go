package model

import (
	"time"

	coreruntime "github.com/josemiguelmelo/orkest/internal/contracts/runtimecatalog"
)

const (
	ImageSourceToolchain = "toolchain"
	ImageSourcePrebuilt  = "prebuilt"
)

type Input struct {
	ImageSource    string              `json:"imageSource,omitempty"`
	PrebuiltImage  string              `json:"prebuiltImage,omitempty"`
	Name           string              `json:"name"`
	Description    string              `json:"description"`
	Runtime        coreruntime.Runtime `json:"runtime,omitempty"`
	ToolchainImage string              `json:"toolchainImage,omitempty"`
}

type Profile struct {
	ExecutionRuntimes []string `json:"executionRuntimes"`
	ID                string   `json:"id"`
	WorkspaceID       string   `json:"workspaceId"`
	Input
	Generation     int64     `json:"generation"`
	Status         string    `json:"status"`
	ExecutionImage string    `json:"executionImage"`
	BuildError     string    `json:"buildError"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type Build struct {
	ExecutionRuntimes []string            `json:"executionRuntimes"`
	ImageSource       string              `json:"imageSource"`
	PrebuiltImage     string              `json:"prebuiltImage,omitempty"`
	ResolvedPrebuilt  string              `json:"resolvedPrebuilt,omitempty"`
	RuntimeVersion    string              `json:"runtimeVersion"`
	ResolvedToolchain string              `json:"resolvedToolchain"`
	ResolvedBase      string              `json:"resolvedBase"`
	ID                string              `json:"id"`
	ProfileID         string              `json:"profileId"`
	WorkspaceID       string              `json:"workspaceId"`
	Generation        int64               `json:"generation"`
	Runtime           coreruntime.Runtime `json:"runtime,omitempty"`
	ToolchainImage    string              `json:"toolchainImage,omitempty"`
	BaseImage         string              `json:"baseImage"`
	Destination       string              `json:"destination"`
	Status            string              `json:"status"`
	ExecutionImage    string              `json:"executionImage"`
	BuildError        string              `json:"buildError"`
	Owner             string              `json:"-"`
	CreatedAt         time.Time           `json:"createdAt"`
}
