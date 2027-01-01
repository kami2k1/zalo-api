package client

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/model"
)

// ErrMobileIDResponse indicates that the server did not return a safe
// positional mapping. No partial mapping is returned with this error.
var ErrMobileIDResponse = errors.New("zalo: invalid mobile ID mapping response")

// ResolveMobileIDs converts the raw numeric owners and senders of a V1 phone
// backup to PC user and group IDs, in request order. Inputs and outputs are
// bare IDs. An empty output slot denotes an explicitly unresolved identifier.
// This endpoint is separate from the global IDs used by V2 partitions.
func (s *ProfileService) ResolveMobileIDs(ctx context.Context, users, groups []model.ID) ([]model.ID, []model.ID, error) {
	if s == nil || s.client == nil {
		return nil, nil, errors.New("zalo: profile service unavailable")
	}
	if len(users) == 0 && len(groups) == 0 {
		return nil, nil, nil
	}
	// PC getnuid, command 12390. It sends integer arrays, omitting an
	// unused namespace. Never convert an ID through a floating point value.
	var req struct {
		Users  []uint64 `json:"fids,omitempty"`
		Groups []uint64 `json:"gids,omitempty"`
	}
	numbers := func(ids []model.ID) ([]uint64, error) {
		values := make([]uint64, len(ids))
		for i, id := range ids {
			n, err := strconv.ParseUint(id.String(), 10, 64)
			if err != nil || n == 0 || strconv.FormatUint(n, 10) != id.String() {
				return nil, errors.New("zalo: expected a positive decimal mobile ID")
			}
			values[i] = n
		}
		return values, nil
	}
	var err error
	if req.Users, err = numbers(users); err != nil {
		return nil, nil, err
	}
	if req.Groups, err = numbers(groups); err != nil {
		return nil, nil, err
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainMobileID, "/api/znoise", 12390, req, nil)
	if err != nil {
		return nil, nil, err
	}
	if err = checkEnvelope(env, 12390); err != nil {
		return nil, nil, err
	}
	var resp struct {
		Users  []model.ID `json:"fids"`
		Groups []model.ID `json:"gids"`
	}
	if json.Unmarshal(env.Data, &resp) != nil || len(resp.Users) != len(users) || len(resp.Groups) != len(groups) {
		return nil, nil, ErrMobileIDResponse
	}
	for k, ids := range [][]model.ID{resp.Users, resp.Groups} {
		for i, id := range ids {
			if k == 1 {
				id = model.ID(strings.TrimPrefix(id.String(), "g"))
			}
			switch id {
			case "", "-1", "0":
				ids[i] = ""
			default:
				if len(id) > 32 || id[0] == '0' || strings.Trim(id.String(), "0123456789") != "" {
					return nil, nil, ErrMobileIDResponse
				}
				ids[i] = id
			}
		}
	}
	return resp.Users, resp.Groups, nil
}
