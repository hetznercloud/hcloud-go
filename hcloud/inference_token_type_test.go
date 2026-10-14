package hcloud

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/mockutil"
)

func TestInferenceTokenTypeClientGet(t *testing.T) {
	t.Run("GetByID", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_token_types/42",
				Status: 200,
				JSONRaw: `{
					"inference_token_type": {
						"id": 42,
						"name": "subscription",
						"kind": "subscription",
						"description": "Subscription",
						"available": true,
						"deprecation": null,
						"prices": {
							"hourly": {
								"net": "0.0274",
								"gross": "0.0327"
							},
							"monthly": {
								"net": "20.0006",
								"gross": "23.8007"
							}
						}
					}
				}`,
			},
		})

		inferenceTokenType, _, err := client.InferenceTokenType.GetByID(ctx, 42)
		require.NoError(t, err)
		require.NotNil(t, inferenceTokenType, "no inference token type")
		assert.Equal(t, int64(42), inferenceTokenType.ID)
		assert.Equal(t, "subscription", inferenceTokenType.Name)
		assert.Equal(t, InferenceTokenKindSubscription, inferenceTokenType.Kind)
		assert.Equal(t, "Subscription", inferenceTokenType.Description)
		assert.True(t, inferenceTokenType.Available)
		assert.Nil(t, inferenceTokenType.Deprecation)
		assert.NotNil(t, inferenceTokenType.Prices.Hourly)
		assert.NotNil(t, inferenceTokenType.Prices.Monthly)
		assert.Equal(t, "0.0274", inferenceTokenType.Prices.Hourly.Net)
		assert.Equal(t, "0.0327", inferenceTokenType.Prices.Hourly.Gross)
		assert.Equal(t, "20.0006", inferenceTokenType.Prices.Monthly.Net)
		assert.Equal(t, "23.8007", inferenceTokenType.Prices.Monthly.Gross)
	})

	t.Run("GetByID (not found)", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			mockutil.NotFoundRequest("GET", "/inference_token_types/1"),
		})

		inferenceTokenType, _, err := client.InferenceTokenType.GetByID(ctx, 1)
		require.NoError(t, err)
		assert.Nil(t, inferenceTokenType, "expected no inference token type")
	})

	t.Run("GetByID (5xx)", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			mockutil.NewErrorRequest("GET", "/inference_token_types/1", 500, "server_error",
				"error within the API backend"),
		})

		_, _, err := client.InferenceTokenType.GetByID(ctx, 1)
		require.Error(t, err)
	})

	t.Run("GetByName", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_token_types?name=foobar",
				Status: 200,
				JSONRaw: `{
						"inference_token_types": [{ "id": 1 }]
					}`,
			},
		})

		inferenceTokenType, _, err := client.InferenceTokenType.GetByName(ctx, "foobar")
		require.NoError(t, err)
		require.NotNil(t, inferenceTokenType, "no inference token type")
		assert.Equal(t, int64(1), inferenceTokenType.ID, "unexpected inference token type ID")
	})

	t.Run("Get (by ID)", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_token_types/42",
				Status: 200,
				JSONRaw: `{
						"inference_token_type": { "id": 42 }
					}`,
			},
		})

		inferenceTokenType, _, err := client.InferenceTokenType.Get(ctx, "42")
		require.NoError(t, err)
		require.NotNil(t, inferenceTokenType, "no inference token type")
		assert.Equal(t, int64(42), inferenceTokenType.ID, "unexpected inference token type ID")
	})

	t.Run("Get (by name)", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_token_types?name=foobar",
				Status: 200,
				JSONRaw: `{
						"inference_token_types": [{ "id": 42 }]
					}`,
			},
		})

		inferenceTokenType, _, err := client.InferenceTokenType.Get(ctx, "foobar")
		require.NoError(t, err)
		require.NotNil(t, inferenceTokenType, "no inference token type")
		assert.Equal(t, int64(42), inferenceTokenType.ID, "unexpected inference token type ID")
	})
}

func TestInferenceTokenTypeClientList(t *testing.T) {
	t.Run("List", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_token_types?page=2&per_page=50",
				Status: 200,
				JSONRaw: `{
				"inference_token_types": [
					{
						"id": 1,
						"name": "usage_based",
						"kind": "usage_based",
						"description": "Usage-based",
						"available": true,
						"deprecation": null,
						"prices": {
							"hourly": {
								"net": "0.0000",
								"gross": "0.0000"
							},
							"monthly": {
								"net": "0.0000",
								"gross": "0.0000"
							}
						}
					},
					{
						"id": 2,
						"name": "subscription",
						"kind": "subscription",
						"description": "Subscription",
						"available": false,
						"deprecation": {
							"announced": "2026-08-01T00:00:00Z",
							"unavailable_after": "2027-02-01T00:00:00Z"
						},
						"prices": {
							"hourly": {
								"net": "0.0274",
								"gross": "0.0327"
							},
							"monthly": {
								"net": "20.0006",
								"gross": "23.8007"
							}
						}
					}
				]
			}`,
			},
		})

		opts := InferenceTokenTypeListOpts{}
		opts.Page = 2
		opts.PerPage = 50
		inferenceTokenTypes, _, err := client.InferenceTokenType.List(ctx, opts)
		require.NoError(t, err)
		assert.Len(t, inferenceTokenTypes, 2, "expected 2 inference token types")
		assert.Equal(t, "usage_based", inferenceTokenTypes[0].Name)
		assert.Equal(t, "subscription", inferenceTokenTypes[1].Name)
		assert.Equal(t, InferenceTokenKindUsageBased, inferenceTokenTypes[0].Kind)
		assert.Equal(t, InferenceTokenKindSubscription, inferenceTokenTypes[1].Kind)
		assert.Equal(t, "Usage-based", inferenceTokenTypes[0].Description)
		assert.Equal(t, "Subscription", inferenceTokenTypes[1].Description)
		assert.Nil(t, inferenceTokenTypes[0].Deprecation)
		assert.NotNil(t, inferenceTokenTypes[1].Deprecation)
		assert.Equal(
			t,
			time.Date(2026, time.August, 1, 0, 0, 0, 0, time.UTC),
			inferenceTokenTypes[1].Deprecation.Announced,
		)
		assert.Equal(
			t,
			time.Date(2027, time.February, 1, 0, 0, 0, 0, time.UTC),
			inferenceTokenTypes[1].Deprecation.UnavailableAfter,
		)
		assert.True(t, inferenceTokenTypes[0].Available)
		assert.False(t, inferenceTokenTypes[1].Available)
		assert.NotNil(t, inferenceTokenTypes[0].Prices.Hourly)
		assert.NotNil(t, inferenceTokenTypes[1].Prices.Hourly)
		assert.NotNil(t, inferenceTokenTypes[0].Prices.Monthly)
		assert.NotNil(t, inferenceTokenTypes[1].Prices.Monthly)
		assert.Equal(t, "0.0000", inferenceTokenTypes[0].Prices.Hourly.Net)
		assert.Equal(t, "0.0000", inferenceTokenTypes[0].Prices.Hourly.Gross)
		assert.Equal(t, "0.0000", inferenceTokenTypes[0].Prices.Monthly.Net)
		assert.Equal(t, "0.0000", inferenceTokenTypes[0].Prices.Monthly.Gross)
		assert.Equal(t, "0.0274", inferenceTokenTypes[1].Prices.Hourly.Net)
		assert.Equal(t, "0.0327", inferenceTokenTypes[1].Prices.Hourly.Gross)
		assert.Equal(t, "20.0006", inferenceTokenTypes[1].Prices.Monthly.Net)
		assert.Equal(t, "23.8007", inferenceTokenTypes[1].Prices.Monthly.Gross)
	})

	t.Run("List (with error)", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_token_types?page=1&per_page=10",
				Status: 404,
				JSONRaw: `{
					"error": {
						"code": "not_found",
						"message": "entity not found",
						"details": null
					}
				}`,
			},
		})

		opts := InferenceTokenTypeListOpts{}
		opts.Page = 1
		opts.PerPage = 10
		_, _, err := client.InferenceTokenType.List(ctx, opts)
		require.Error(t, err)
	})
}

func TestInferenceTokenTypeClientAll(t *testing.T) {
	t.Run("All", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_token_types?page=1&per_page=50",
				Status: 200,
				JSONRaw: `{
				"inference_token_types": [
					{ "id": 1 },
					{ "id": 2 },
					{ "id": 3 }
				],
				"meta": {"pagination": {"page": 1, "last_page": 1, "per_page": 50, "next_page": null, "previous_page": null, "total_entries": 3}}
			}`,
			},
		})

		inferenceTokenTypes, err := client.InferenceTokenType.All(ctx)
		require.NoError(t, err, "fetching all inference token_types failed")
		assert.Len(t, inferenceTokenTypes, 3, "expected 3 inference token_types")
		assert.Equal(t, int64(1), inferenceTokenTypes[0].ID)
		assert.Equal(t, int64(2), inferenceTokenTypes[1].ID)
		assert.Equal(t, int64(3), inferenceTokenTypes[2].ID)
	})

	t.Run("AllWithOpts", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_token_types?page=1&per_page=2",
				Status: 200,
				JSONRaw: `{
				"inference_token_types": [
					{ "id": 1 },
					{ "id": 2 }
				],
				"meta": {"pagination": {"page": 1, "last_page": 2, "per_page": 2, "next_page": 2, "previous_page": null, "total_entries": 3}}
			}`,
			},
			{
				Method: "GET", Path: "/inference_token_types?page=2&per_page=2",
				Status: 200,
				JSONRaw: `{
				"inference_token_types": [
					{ "id": 3 }
				],
				"meta": {"pagination": {"page": 2, "last_page": 2, "per_page": 2, "next_page": null, "previous_page": 1, "total_entries": 3}}
			}`,
			},
		})

		inferenceTokenTypes, err := client.InferenceTokenType.AllWithOpts(ctx, InferenceTokenTypeListOpts{
			ListOpts: ListOpts{PerPage: 2},
		})
		require.NoError(t, err, "fetching all inference token_types failed")
		assert.Len(t, inferenceTokenTypes, 3, "expected 3 inference token_types")
		assert.Equal(t, int64(1), inferenceTokenTypes[0].ID)
		assert.Equal(t, int64(2), inferenceTokenTypes[1].ID)
		assert.Equal(t, int64(3), inferenceTokenTypes[2].ID)
	})
}
