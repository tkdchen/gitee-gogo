package gitee

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/google/go-querystring/query"
)

type Sha struct {
	Sha *string `json:"sha,omitempty"`
	Url *string `json:"url,omitempty"`
}

type UserContact struct {
	Name  *string `json:"name,omitempty"`
	Date  *string `json:"date,omitempty"`
	Email *string `json:"email,omitempty"`
}

type UserProfile struct {
	Id                *int    `json:"id,omitempty"`
	Login             *string `json:"login,omitempty"`
	Name              *string `json:"name,omitempty"`
	AvatarURL         *string `json:"avatar_url,omitempty"`
	Url               *string `json:"url,omitempty"`
	HtmlURL           *string `json:"html_url,omitempty"`
	Remark            *string `json:"remark,omitempty"`
	FollowersURL      *string `json:"followers_url,omitempty"`
	FollowingURL      *string `json:"following_url,omitempty"`
	GistsURL          *string `json:"gists_url,omitempty"`
	StarredURL        *string `json:"starred_url,omitempty"`
	SubscriptionsURL  *string `json:"subscriptions_url,omitempty"`
	OrganizationsURL  *string `json:"organizations_url,omitempty"`
	RepositoriesURL   *string `json:"repos_url,omitempty"`
	EventsURL         *string `json:"events_url,omitempty"`
	ReceivedEventsURL *string `json:"received_events_url,omitempty"`
	Type              *string `json:"type,omitempty"`
}

type NestedCommit struct {
	URL       *string      `json:"url,omitempty"`
	Message   *string      `json:"message,omitempty"`
	Author    *UserContact `json:"author,omitempty"`
	Committer *UserContact `json:"committer,omitempty"`
	Tree      *Sha         `json:"tree,omitempty"`
}

type Commit struct {
	Sha          *string       `json:"sha,omitempty"`
	URL          *string       `json:"url,omitempty"`
	HtmlURL      *string       `json:"html_url,omitempty"`
	CommentsURL  *string       `json:"comments_url,omitempty"`
	NestedCommit *NestedCommit `json:"commit,omitempty"`
	Author       *UserProfile  `json:"author,omitempty"`
	Committer    *UserProfile  `json:"committer,omitempty"`
	Parents      *[]Sha        `json:"parents,omitempty"`
}

type Branch struct {
	Name          *string    `json:"name,omitempty"`
	Commit        *Commit    `json:"commit,omitempty"`
	Links         *SlimLinks `json:"_links,omitempty"`
	Protected     *bool      `json:"protected,omitempty"`
	ProtectionURL *string    `json:"protection_url,omitempty"`
}

type BranchesService struct {
	client *Client
}

type BranchesListOptions struct {
	Sort    *string `url:"sort,omitempty"`     // Sort by name or updated.
	Page    *int    `url:"page,omitempty"`     // Page number.
	PerPage *int    `url:"per_page,omitempty"` // Number of items per page.
}

// List lists branches of a repository.
// Reference: https://gitee.com/api/v5/swagger#/getV5ReposOwnerRepoBranches
func (s *BranchesService) List(ctx context.Context, owner, repo string, opts *BranchesListOptions) ([]*Branch, *Response, error) {
	endpointUrl, err := url.Parse(fmt.Sprintf("repos/%v/%v/branches", owner, repo))
	if err != nil {
		return nil, nil, err
	}

	params, err := query.Values(opts)
	if err != nil {
		return nil, nil, fmt.Errorf("error on parsing branch list options: %w", err)
	}
	endpointUrl.RawQuery = params.Encode()

	req, err := s.client.NewRequest(http.MethodGet, endpointUrl.String(), nil)
	if err != nil {
		return nil, nil, err
	}

	branches := new([]*Branch)
	resp, err := s.client.Do(ctx, req, branches)
	if err != nil {
		return nil, resp, err
	}
	return *branches, resp, nil
}

// Reference: https://gitee.com/api/v5/swagger#/getV5ReposOwnerRepoBranchesBranch
func (s *BranchesService) Get(ctx context.Context, owner, repo, branch string) (*Branch, *Response, error) {
	endpointUrl := fmt.Sprintf("repos/%v/%v/branches/%v", owner, repo, branch)
	req, err := s.client.NewRequest("GET", endpointUrl, nil)
	if err != nil {
		return nil, nil, err
	}
	branchObj := new(Branch)
	resp, err := s.client.Do(ctx, req, branchObj)
	if err != nil {
		return nil, resp, err
	}
	return branchObj, resp, nil
}

type BranchCreationOptions struct {
	Reference  *string `json:"refs,omitempty"`
	BranchName *string `json:"branch_name,omitempty"`
}

// Create creates a new branch based on reference specified by ref.
// Argument ref can be a branch name e.g. main.
// Reference: https://gitee.com/api/v5/swagger#/postV5ReposOwnerRepoBranches
func (s *BranchesService) Create(ctx context.Context, owner, repo string, opts *BranchCreationOptions) (*Branch, *Response, error) {
	endpointUrl, _ := url.Parse(fmt.Sprintf("repos/%v/%v/branches", owner, repo))
	req, err := s.client.NewRequest(http.MethodPost, endpointUrl.String(), opts)
	if err != nil {
		return nil, nil, err
	}
	branchObj := new(Branch)
	resp, err := s.client.Do(ctx, req, branchObj)
	if err != nil {
		return nil, resp, err
	}
	return branchObj, resp, nil
}

// Delete deletes a branch. Unfortunately, gitee hasn't provided an API for branch deletion.
func (s *BranchesService) Delete(ctx context.Context, owner, repo, branch string) (*Branch, *Response, error) {
	return nil, nil, fmt.Errorf("gitee service does not have endpoint to delete a branch")
}
