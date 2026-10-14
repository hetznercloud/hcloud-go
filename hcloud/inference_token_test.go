package hcloud

import (
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/mockutil"
)

func TestInferenceTokenClientGet(t *testing.T) {
	t.Run("GetByID", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_tokens/42",
				Status: 200,
				JSONRaw: `{
					"inference_token": {
						"id": 42,
						"name": "prod-chatbot",
						"labels": {
							"environment": "prod",
							"example.com/my": "label",
							"just-a-key": ""
						},
						"inference_token_type": {
							"id": 1,
							"name": "usage_based",
							"kind": "subscription",
							"description": "Subscription",
							"available": true,
							"deprecation": {
								"unavailable_after": "2023-09-01T00:00:00Z",
								"announced": "2023-06-01T00:00:00Z"
							},
							"price_hourly": {
								"net": "1.0000",
								"gross": "1.1900"
							},
							"price_monthly": {
								"net": "1.0000",
								"gross": "1.1900"
							}
						},
						"key_prefix": "hit_a1b2c3d4",
						"cost_cap": {
							"net": "1.0000",
							"gross": "1.1900"
						},
						"usage": {
							"net": "1.0000",
							"gross": "1.1900"
						},
						"created": "2016-01-30T23:55:00Z"
					}
				}`,
			},
		})

		inferenceToken, _, err := client.InferenceToken.GetByID(ctx, 42)
		require.NoError(t, err)
		require.NotNil(t, inferenceToken, "no inference token")
		assert.Equal(t, int64(42), inferenceToken.ID)
		assert.Equal(t, "prod-chatbot", inferenceToken.Name)

		labels := inferenceToken.Labels
		assert.Len(t, labels, 3)
		assert.NotNil(t, labels["environment"])
		assert.NotNil(t, labels["example.com/my"])
		assert.NotNil(t, labels["just-a-key"])
		assert.Equal(t, "prod", labels["environment"])
		assert.Equal(t, "label", labels["example.com/my"])
		assert.Empty(t, labels["just-a-key"])

		assert.IsType(t, &InferenceTokenType{}, inferenceToken.InferenceTokenType)
		assert.Equal(t, int64(1), inferenceToken.InferenceTokenType.ID)
		assert.Equal(t, "usage_based", inferenceToken.InferenceTokenType.Name)
		assert.Equal(t, "hit_a1b2c3d4", inferenceToken.KeyPrefix)
		assert.NotNil(t, inferenceToken.CostCap)
		assert.Equal(t, "1.0000", inferenceToken.CostCap.Net)
		assert.Equal(t, "1.1900", inferenceToken.CostCap.Gross)
		assert.Equal(t, "1.0000", inferenceToken.Usage.Net)
		assert.Equal(t, "1.1900", inferenceToken.Usage.Gross)
		assert.Equal(t,
			time.Date(2016, 1, 30, 23, 55, 0, 0, time.UTC),
			inferenceToken.Created,
		)
	})

	t.Run("GetByID (not found)", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			mockutil.NotFoundRequest("GET", "/inference_tokens/1"),
		})

		inferenceToken, _, err := client.InferenceToken.GetByID(ctx, 1)
		require.NoError(t, err)
		assert.Nil(t, inferenceToken, "expected no inference token")
	})

	t.Run("GetByID (5xx)", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_tokens/1",
				Status: 500,
				JSONRaw: `{
						"error": {
							"code": "server_error",
							"message": "error within the API backend",
							"details": null
						}
					}`,
			},
		})

		_, _, err := client.InferenceToken.GetByID(ctx, 1)
		require.Error(t, err)
	})

	t.Run("GetByName", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_tokens?name=foobar",
				Status: 200,
				JSONRaw: `{
					"inference_tokens": [{ "id": 1 }]
				}`,
			},
		})

		inferenceToken, _, err := client.InferenceToken.GetByName(ctx, "foobar")
		require.NoError(t, err)
		require.NotNil(t, inferenceToken, "no inference token")
		assert.Equal(t, int64(1), inferenceToken.ID)
	})

	t.Run("Get (by ID)", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_tokens/42",
				Status: 200,
				JSONRaw: `{
					"inference_token": { "id": 42 }
				}`,
			},
		})

		inferenceToken, _, err := client.InferenceToken.Get(ctx, "42")
		require.NoError(t, err)
		require.NotNil(t, inferenceToken, "no inference token")
		assert.Equal(t, int64(42), inferenceToken.ID)
	})

	t.Run("Get (by name)", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_tokens?name=foobar",
				Status: 200,
				JSONRaw: `{
					"inference_tokens": [{ "id": 42 }]
				}`,
			},
		})

		inferenceToken, _, err := client.InferenceToken.Get(ctx, "foobar")
		require.NoError(t, err)
		require.NotNil(t, inferenceToken, "no inference token")
		assert.Equal(t, int64(42), inferenceToken.ID)
	})
}

func TestInferenceTokenClientList(t *testing.T) {
	t.Run("List", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_tokens?page=2&per_page=50",
				Status: 200,
				JSONRaw: `{
					"inference_tokens": [
						{ "id": 1, "name": "token1" },
						{ "id": 9, "name": "token2" }
					]
				}`,
			},
		})

		opts := InferenceTokenListOpts{}
		opts.Page = 2
		opts.PerPage = 50
		inferenceTokens, _, err := client.InferenceToken.List(ctx, opts)
		require.NoError(t, err)
		assert.Len(t, inferenceTokens, 2, "expected 2 inference tokens")
		assert.Equal(t, int64(1), inferenceTokens[0].ID)
		assert.Equal(t, int64(9), inferenceTokens[1].ID)
		assert.Equal(t, "token1", inferenceTokens[0].Name)
		assert.Equal(t, "token2", inferenceTokens[1].Name)
	})

	t.Run("List (with error)", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_tokens?page=1&per_page=10",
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

		opts := InferenceTokenListOpts{}
		opts.Page = 1
		opts.PerPage = 10
		_, _, err := client.InferenceToken.List(ctx, opts)
		require.Error(t, err)
	})

	t.Run("List (with filters)", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_tokens?inference_token_type=subscription&label_selector=just-a-key&page=2&per_page=50&sort=created&sort=id%3Adesc",
				Status: 200,
				JSONRaw: `{
					"inference_tokens": [
						{ "id": 42, "name": "old token", "created": "2025-01-01T13:00:00Z" },
						{ "id": 99, "name": "new token", "created": "2026-02-14T11:00:00Z" }
					]
				}`,
			},
		})

		opts := InferenceTokenListOpts{}
		opts.Page = 2
		opts.PerPage = 50
		opts.Sort = []string{"created", "id:desc"}
		opts.InferenceTokenType = &InferenceTokenType{Name: "subscription"}
		opts.LabelSelector = "just-a-key"
		inferenceTokens, _, err := client.InferenceToken.List(ctx, opts)
		require.NoError(t, err)
		assert.Len(t, inferenceTokens, 2, "expected 2 inference tokens")
		assert.Equal(t, int64(42), inferenceTokens[0].ID)
		assert.Equal(t, int64(99), inferenceTokens[1].ID)
		assert.Equal(t, "old token", inferenceTokens[0].Name)
		assert.Equal(t, "new token", inferenceTokens[1].Name)
		assert.Equal(t,
			time.Date(2025, 1, 1, 13, 0, 0, 0, time.UTC),
			inferenceTokens[0].Created,
		)
		assert.Equal(t,
			time.Date(2026, 2, 14, 11, 0, 0, 0, time.UTC),
			inferenceTokens[1].Created,
		)
	})
}

func TestInferenceTokenClientAll(t *testing.T) {
	t.Run("All", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_tokens?page=1&per_page=50",
				Status: 200,
				JSONRaw: `{
				"inference_tokens": [
					{ "id": 1 },
					{ "id": 2 },
					{ "id": 3 }
				],
				"meta": {"pagination": {"page": 1, "last_page": 1, "per_page": 50, "next_page": null, "previous_page": null, "total_entries": 3}}
			}`,
			},
		})

		inferenceTokens, err := client.InferenceToken.All(ctx)
		require.NoError(t, err, "fetching all inference tokens failed")
		assert.Len(t, inferenceTokens, 3, "expected 3 inference tokens")
		assert.Equal(t, int64(1), inferenceTokens[0].ID)
		assert.Equal(t, int64(2), inferenceTokens[1].ID)
		assert.Equal(t, int64(3), inferenceTokens[2].ID)
	})

	t.Run("AllWithOpts", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_tokens?page=1&per_page=2",
				Status: 200,
				JSONRaw: `{
				"inference_tokens": [
					{ "id": 1 },
					{ "id": 2 }
				],
				"meta": {"pagination": {"page": 1, "last_page": 2, "per_page": 2, "next_page": 2, "previous_page": null, "total_entries": 3}}
			}`,
			},
			{
				Method: "GET", Path: "/inference_tokens?page=2&per_page=2",
				Status: 200,
				JSONRaw: `{
				"inference_tokens": [
					{ "id": 3 }
				],
				"meta": {"pagination": {"page": 2, "last_page": 2, "per_page": 2, "next_page": null, "previous_page": 1, "total_entries": 3}}
			}`,
			},
		})

		inferenceTokens, err := client.InferenceToken.AllWithOpts(ctx, InferenceTokenListOpts{
			ListOpts: ListOpts{PerPage: 2},
		})
		require.NoError(t, err, "fetching all inference tokens failed")
		assert.Len(t, inferenceTokens, 3, "expected 3 inference tokens")
		assert.Equal(t, int64(1), inferenceTokens[0].ID)
		assert.Equal(t, int64(2), inferenceTokens[1].ID)
		assert.Equal(t, int64(3), inferenceTokens[2].ID)
	})
}

func TestInferenceTokenClientCreate(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "POST", Path: "/inference_tokens",
				Status: 201,
				Want: func(t *testing.T, r *http.Request) {
					body, err := io.ReadAll(r.Body)
					require.NoError(t, err)

					assert.JSONEq(t, `{
						"name": "prod-chatbot",
						"labels": {
							"env": "production"
						},
						"inference_token_type": "usage_based",
						"cost_cap": {
							"net": "100.00"
						}
					}`, string(body))
				},
				JSONRaw: `{
					"inference_token": {
						"id": 42,
						"name": "prod-chatbot",
						"labels": {
							"env": "production"
						},
						"inference_token_type": {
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
						"key_prefix": "hit_a1b2c3d4",
						"cost_cap": {
							"net": "100.0000",
							"gross": "119.0000"
						},
						"usage": {
							"net": "0.0000",
							"gross": "0.0000"
						},
						"created": "2026-09-14T08:12:33Z"
					},
					"key": "hit_a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6q7r8s9t0u1v2w3x4"
				}`,
			},
		})

		opts := InferenceTokenCreateOpts{
			Name:               "prod-chatbot",
			CostCap:            &InferenceTokenOptsCostCap{Net: "100.00"},
			InferenceTokenType: &InferenceTokenType{Name: "usage_based"},
			Labels:             map[string]string{"env": "production"},
		}
		result, _, err := client.InferenceToken.Create(ctx, opts)
		require.NoError(t, err)
		require.NotNil(t, result.InferenceToken)
		require.NotEmpty(t, result.Key)

		token := result.InferenceToken
		assert.Equal(t, int64(42), token.ID)
		assert.Equal(t, "prod-chatbot", token.Name)
		assert.Equal(t, map[string]string{"env": "production"}, token.Labels)
		assert.Equal(t, "hit_a1b2c3d4", token.KeyPrefix)
		assert.Equal(t, time.Date(2026, 9, 14, 8, 12, 33, 0, time.UTC), token.Created)

		require.NotNil(t, token.InferenceTokenType)
		assert.Equal(t, int64(1), token.InferenceTokenType.ID)
		assert.Equal(t, "usage_based", token.InferenceTokenType.Name)
		assert.Equal(t, InferenceTokenKindUsageBased, token.InferenceTokenType.Kind)
		assert.Equal(t, "Usage-based", token.InferenceTokenType.Description)
		assert.True(t, token.InferenceTokenType.Available)
		assert.Nil(t, token.InferenceTokenType.Deprecation)
		assert.Equal(t, "0.0000", token.InferenceTokenType.Prices.Hourly.Net)
		assert.Equal(t, "0.0000", token.InferenceTokenType.Prices.Hourly.Gross)
		assert.Equal(t, "0.0000", token.InferenceTokenType.Prices.Monthly.Net)
		assert.Equal(t, "0.0000", token.InferenceTokenType.Prices.Monthly.Gross)

		require.NotNil(t, token.CostCap)
		assert.Equal(t, "100.0000", token.CostCap.Net)
		assert.Equal(t, "119.0000", token.CostCap.Gross)
		assert.Equal(t, "0.0000", token.Usage.Net)
		assert.Equal(t, "0.0000", token.Usage.Gross)

		assert.Equal(t, "hit_a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6q7r8s9t0u1v2w3x4", result.Key)
	})
	t.Run("Create (with InferenceTokenType ID)", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "POST", Path: "/inference_tokens",
				Status: 201,
				Want: func(t *testing.T, r *http.Request) {
					body, err := io.ReadAll(r.Body)
					require.NoError(t, err)

					assert.JSONEq(t, `{
						"name": "prod-chatbot",
						"inference_token_type": 1
					}`, string(body))
				},
				JSONRaw: `{
					"inference_token": {
						"id": 42,
						"name": "prod-chatbot",
						"inference_token_type": {
							"id": 1,
							"name": "subscription",
							"kind": "subscription"
						}
					},
					"key": "hit_a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6q7r8s9t0u1v2w3x4"
				}`,
			},
		})

		opts := InferenceTokenCreateOpts{
			Name:               "prod-chatbot",
			InferenceTokenType: &InferenceTokenType{ID: 1},
		}
		result, _, err := client.InferenceToken.Create(ctx, opts)
		require.NoError(t, err)
		require.NotNil(t, result.InferenceToken)
		require.NotEmpty(t, result.Key)

		token := result.InferenceToken
		assert.Equal(t, int64(42), token.ID)
		assert.Equal(t, "prod-chatbot", token.Name)

		require.NotNil(t, token.InferenceTokenType)
		assert.Equal(t, int64(1), token.InferenceTokenType.ID)
		assert.Equal(t, "subscription", token.InferenceTokenType.Name)
		assert.Equal(t, InferenceTokenKindSubscription, token.InferenceTokenType.Kind)

		require.Nil(t, token.CostCap)

		assert.Equal(t, "hit_a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6q7r8s9t0u1v2w3x4", result.Key)
	})
}

func TestInferenceTokenClientUpdate(t *testing.T) {
	t.Run("full", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "PUT", Path: "/inference_tokens/42",
				Status: 200,
				Want: func(t *testing.T, r *http.Request) {
					body, err := io.ReadAll(r.Body)
					require.NoError(t, err)

					assert.JSONEq(t, `{
						"name": "prod-chatbot-eu",
						"cost_cap": {
							"net": "250.00"
						},
						"labels": {
							"environment": "prod",
							"additional": "label"
						}
					}`, string(body))
				},
				JSONRaw: `{
					"inference_token": {
						"id": 42,
						"name": "prod-chatbot-eu",
						"inference_token_type": {
							"id": 1,
							"name": "subscription",
							"kind": "subscription",
							"deprecation": {
								"unavailable_after": "2023-09-01T00:00:00Z",
								"announced": "2023-06-01T00:00:00Z"
							}
						},
						"cost_cap": {
							"net": "250.0000",
							"gross": "297.5000"
						},
						"labels": {
							"environment": "prod",
							"additional": "label"
						}
					}
				}`,
			},
		})

		inferenceToken := &InferenceToken{ID: 42}
		opts := InferenceTokenUpdateOpts{
			Name:    "prod-chatbot-eu",
			CostCap: &InferenceTokenOptsCostCap{Net: "250.00"},
			Labels: map[string]string{
				"environment": "prod",
				"additional":  "label",
			},
		}
		inferenceToken, _, err := client.InferenceToken.Update(ctx, inferenceToken, opts)
		require.NoError(t, err)
		require.NotNil(t, inferenceToken)
		assert.Equal(t, int64(42), inferenceToken.ID)
		assert.Equal(t, "prod-chatbot-eu", inferenceToken.Name)

		labels := inferenceToken.Labels
		assert.NotEmpty(t, labels)
		assert.Len(t, labels, 2)
		assert.NotNil(t, labels["environment"])
		assert.NotNil(t, labels["additional"])
		assert.Equal(t, "prod", labels["environment"])
		assert.Equal(t, "label", labels["additional"])

		require.NotNil(t, inferenceToken.InferenceTokenType)
		assert.Equal(t, int64(1), inferenceToken.InferenceTokenType.ID)
		assert.Equal(t, "subscription", inferenceToken.InferenceTokenType.Name)
		assert.Equal(t, InferenceTokenKindSubscription, inferenceToken.InferenceTokenType.Kind)

		require.NotNil(t, inferenceToken.InferenceTokenType.Deprecation)
		assert.Equal(
			t,
			time.Date(2023, 9, 1, 0, 0, 0, 0, time.UTC),
			inferenceToken.InferenceTokenType.Deprecation.UnavailableAfter,
		)
		assert.Equal(
			t,
			time.Date(2023, 6, 1, 0, 0, 0, 0, time.UTC),
			inferenceToken.InferenceTokenType.Deprecation.Announced,
		)

		require.NotNil(t, inferenceToken.CostCap)
		assert.Equal(t, "250.0000", inferenceToken.CostCap.Net)
		assert.Equal(t, "297.5000", inferenceToken.CostCap.Gross)
	})

	t.Run("minimal", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "PUT", Path: "/inference_tokens/42",
				Status: 200,
				Want: func(t *testing.T, r *http.Request) {
					body, err := io.ReadAll(r.Body)
					require.NoError(t, err)
					assert.JSONEq(t, `{}`, string(body))
				},
				JSONRaw: `{
					"inference_token": { "id": 42 }
				}`,
			},
		})

		inferenceToken := &InferenceToken{ID: 42}
		inferenceToken, resp, err := client.InferenceToken.Update(ctx, inferenceToken, InferenceTokenUpdateOpts{})
		require.NoError(t, err)
		require.NotNil(t, resp)
		require.NotNil(t, inferenceToken)
		assert.Equal(t, int64(42), inferenceToken.ID)
	})
}

func TestInferenceTokenClientDelete(t *testing.T) {
	ctx, server, client := makeTestUtils(t)

	server.Expect([]mockutil.Request{
		{
			Method: "DELETE", Path: "/inference_tokens/42",
			Status: 204,
		},
	})

	inferenceToken := &InferenceToken{ID: 42}

	resp, err := client.InferenceToken.Delete(ctx, inferenceToken)
	require.NoError(t, err)
	require.NotNil(t, resp)
}

func TestInferenceTokenClientListInferenceModels(t *testing.T) {
	t.Run("ListInferenceModels", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_tokens/42/models?page=2&per_page=50",
				Status: 200,
				JSONRaw: `{
					"models": [
						{
							"inference_token": 42,
							"id": 1,
							"name": "model1",
							"description": "Model 1",
							"category": "public",
							"quantization": "BF16",
							"parameter_size": "27B",
							"context_size": 32768,
							"tasks": ["chat", "code", "tool_calling"],
							"icon": "https://example.com/provider/model1.svg",
							"deprecation": null,
							"request_limit": 100,
							"usages": {
								"unbatched": {
									"input": {
										"amount": "12400000.000",
										"usage": {
											"net": "3.1000",
											"gross": "3.6890"
										}
									},
									"cached": null,
									"output": null,
									"hours": null
								},
								"batched": {
									"input": null,
									"cached": null,
									"output": null,
									"hours": null
								}
							}
						},
						{ "id": 9, "name": "model2" }
					]
				}`,
			},
		})

		result, _, err := client.InferenceToken.ListModels(ctx,
			&InferenceToken{ID: 42},
			InferenceTokenModelListOpts{
				ListOpts: ListOpts{Page: 2, PerPage: 50},
			},
		)
		require.NoError(t, err)
		assert.Len(t, result, 2, "expected 2 inference models")

		model := result[0]
		assert.Equal(t, int64(1), model.ID)
		assert.Equal(t, "model1", result[0].Name)
		assert.Equal(t, "Model 1", result[0].Description)
		assert.NotNil(t, model.InferenceToken)
		assert.Equal(t, int64(42), model.InferenceToken.ID)
		assert.NotNil(t, model.Category)
		assert.NotNil(t, model.Quantization)
		assert.NotNil(t, model.ParameterSize)
		assert.Equal(t, "public", model.Category)
		assert.Equal(t, new("BF16"), model.Quantization)
		assert.Equal(t, new("27B"), model.ParameterSize)
		assert.Equal(t, new(int64(32*1024)), model.ContextSize)
		assert.Len(t, model.Tasks, 3)
		assert.NotNil(t, model.Icon)
		assert.Equal(t, new("https://example.com/provider/model1.svg"), model.Icon)
		assert.Nil(t, model.Deprecation)
		assert.Equal(t, 100, model.RequestLimit)
		assert.IsType(t, InferenceTokenModelUsages{}, model.Usages)
		assert.IsType(t, InferenceTokenModelUsageBatched{}, model.Usages.Batched)
		assert.IsType(t, InferenceTokenModelUsageUnbatched{}, model.Usages.Unbatched)
		assert.NotNil(t, model.Usages.Unbatched.Input)
		assert.Equal(t, "12400000.000", model.Usages.Unbatched.Input.Amount)
		assert.IsType(t, Price{}, model.Usages.Unbatched.Input.Usage)
		assert.Equal(t, "3.1000", model.Usages.Unbatched.Input.Usage.Net)
		assert.Equal(t, "3.6890", model.Usages.Unbatched.Input.Usage.Gross)
		assert.Nil(t, model.Usages.Unbatched.Cached)
		assert.Nil(t, model.Usages.Unbatched.Output)
		assert.Nil(t, model.Usages.Unbatched.Hours)
		assert.Nil(t, model.Usages.Batched.Input)
		assert.Nil(t, model.Usages.Batched.Cached)
		assert.Nil(t, model.Usages.Batched.Output)
		assert.Nil(t, model.Usages.Batched.Hours)

		assert.Equal(t, int64(9), result[1].ID)
		assert.Equal(t, "model2", result[1].Name)
	})
}

func TestInferenceTokenClientAllModels(t *testing.T) {

	t.Run("AllModelsWithOpts", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_tokens/42/models?page=1&per_page=50",
				Status: 200,
				JSONRaw: `{
					"models": [
						{ "inference_token": 42, "id": 1 },
						{ "inference_token": 42, "id": 2 }
					]
				}`,
			},
		})

		result, err := client.InferenceToken.AllModelsWithOpts(ctx,
			&InferenceToken{ID: 42},
			InferenceTokenModelListOpts{
				ListOpts: ListOpts{Page: 1, PerPage: 50},
			},
		)
		require.NoError(t, err)
		assert.Len(t, result, 2)
		assert.Equal(t, int64(1), result[0].ID)
		assert.Equal(t, int64(2), result[1].ID)
	})

	t.Run("AllModels", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_tokens/42/models?page=1&per_page=50",
				Status: 200,
				JSONRaw: `{
					"models": [
						{ "inference_token": 42, "id": 1 },
						{ "inference_token": 42, "id": 2 }
					]
				}`,
			},
		})

		result, err := client.InferenceToken.AllModels(ctx, &InferenceToken{ID: 42})
		require.NoError(t, err)
		assert.Len(t, result, 2)
		assert.Equal(t, int64(1), result[0].ID)
		assert.Equal(t, int64(2), result[1].ID)
	})
}
