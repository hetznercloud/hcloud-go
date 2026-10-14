package hcloud

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hetznercloud/hcloud-go/v2/hcloud/exp/mockutil"
)

func TestInferenceModelClientGet(t *testing.T) {
	t.Run("GetByID", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_models/42",
				Status: 200,
				JSONRaw: `
					{
						"inference_model": {
							"id": 42,
							"name": "Qwen/Qwen3.8-27B",
							"description": "Qwen3.8 27B",
							"category": "public",
							"quantization": "BF16",
							"parameter_size": "27B",
							"context_size": 32768,
							"tasks": ["chat", "code", "tool_calling"],
							"icon": null,
							"deprecation": null,
							"prices": {
								"unbatched": {
									"input": {"net": "0.2500", "gross": "0.2975"},
									"cached": {"net": "0.0500", "gross": "0.0595"},
									"output": {"net": "0.6000", "gross": "0.7140"},
									"hours": null
								},
								"batched": {"input": null, "cached": null, "output": null, "hours": null}
							}
						}
					}`,
			},
		})

		inferenceModel, _, err := client.InferenceModel.GetByID(ctx, 42)
		require.NoError(t, err)
		require.NotNil(t, inferenceModel, "no inference model")
		assert.Equal(t, int64(42), inferenceModel.ID)
		assert.Equal(t, "Qwen/Qwen3.8-27B", inferenceModel.Name)
		assert.Equal(t, "Qwen3.8 27B", inferenceModel.Description)
		assert.NotNil(t, inferenceModel.ParameterSize)
		assert.Equal(t, "27B", *inferenceModel.ParameterSize)
		assert.Nil(t, inferenceModel.Icon)
		assert.Len(t, inferenceModel.Tasks, 3)
		assert.Nil(t, inferenceModel.Deprecation)
	})

	t.Run("GetByID (not found)", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_models/1",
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

		inferenceModel, _, err := client.InferenceModel.GetByID(ctx, 1)
		require.NoError(t, err)
		assert.Nil(t, inferenceModel, "expected no inference model")
	})

	t.Run("GetByID (5xx)", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_models/1",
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

		_, _, err := client.InferenceModel.GetByID(ctx, 1)
		require.Error(t, err)
	})

	t.Run("GetByName", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_models?name=foobar",
				Status: 200,
				JSONRaw: `{
					"inference_models": [{ "id": 1 }]
				}`,
			},
		})

		inferenceModel, _, err := client.InferenceModel.GetByName(ctx, "foobar")
		require.NoError(t, err)
		require.NotNil(t, inferenceModel, "no inference model")
		assert.Equal(t, int64(1), inferenceModel.ID)
	})

	t.Run("Get (by ID)", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_models/42",
				Status: 200,
				JSONRaw: `{
					"inference_model": { "id": 42 }
				}`,
			},
		})

		inferenceModel, _, err := client.InferenceModel.Get(ctx, "42")
		require.NoError(t, err)
		require.NotNil(t, inferenceModel, "no inference model")
		assert.Equal(t, int64(42), inferenceModel.ID)
	})

	t.Run("Get (by name)", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_models?name=foobar",
				Status: 200,
				JSONRaw: `{
					"inference_models": [{ "id": 42 }]
				}`,
			},
		})

		inferenceModel, _, err := client.InferenceModel.Get(ctx, "foobar")
		require.NoError(t, err)
		require.NotNil(t, inferenceModel, "no inference model")
		assert.Equal(t, int64(42), inferenceModel.ID)
	})
}

func TestInferenceModelClientList(t *testing.T) {
	t.Run("List", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_models?page=2&per_page=50",
				Status: 200,
				JSONRaw: `{
				"inference_models": [
					{
						"id": 7,
						"name": "Qwen/Qwen3.8-27B",
						"description": "Qwen3.8 27B",
						"category": "public",
						"quantization": "BF16",
						"parameter_size": "27B",
						"context_size": 32768,
						"tasks": ["chat", "code", "tool_calling"],
						"icon": null,
						"deprecation": null,
						"prices": {
							"unbatched": {
								"input": {"net": "0.2500", "gross": "0.2975"},
								"cached": {"net": "0.0500", "gross": "0.0595"},
								"output": {"net": "0.6000", "gross": "0.7140"},
								"hours": null
							},
							"batched": {"input": null, "cached": null, "output": null, "hours": null}
						}
					},
					{
						"id": 9,
						"name": "openai/whisper-1",
						"description": "whisper 1",
						"category": "public",
						"quantization": "FP16",
						"parameter_size": null,
						"context_size": 448,
						"tasks": ["transcription"],
						"icon": "https://example.com/openai/whisper-1.png",
						"deprecation": {
							"unavailable_after": "2027-02-01T00:00:00Z",
							"announced": "2026-08-01T00:00:00Z"
						},
						"prices": {
							"unbatched": {
								"input": null,
								"cached": null,
								"output": null,
								"hours": {"net": "0.3600", "gross": "0.4284"}
							},
							"batched": {"input": null, "cached": null, "output": null, "hours": null}
						}
					}
				]
			}`,
			},
		})

		opts := InferenceModelListOpts{}
		opts.Page = 2
		opts.PerPage = 50
		inferenceModels, _, err := client.InferenceModel.List(ctx, opts)
		require.NoError(t, err)
		assert.Len(t, inferenceModels, 2, "expected 2 inference models")
		assert.Equal(t, "Qwen/Qwen3.8-27B", inferenceModels[0].Name)
		assert.Equal(t, "openai/whisper-1", inferenceModels[1].Name)
		assert.NotNil(t, inferenceModels[0].ParameterSize)
		assert.Nil(t, inferenceModels[1].ParameterSize)
		assert.Equal(t, "27B", *inferenceModels[0].ParameterSize)
		assert.Nil(t, inferenceModels[0].Icon)
		assert.NotNil(t, inferenceModels[1].Icon)
		assert.Equal(t, "https://example.com/openai/whisper-1.png", *inferenceModels[1].Icon)
		assert.Len(t, inferenceModels[0].Tasks, 3)
		assert.Len(t, inferenceModels[1].Tasks, 1)
		assert.Equal(t, "transcription", inferenceModels[1].Tasks[0])
		assert.Nil(t, inferenceModels[0].Deprecation)
		assert.NotNil(t, inferenceModels[1].Deprecation)
		assert.Equal(
			t,
			time.Date(2026, time.August, 1, 0, 0, 0, 0, time.UTC),
			inferenceModels[1].Deprecation.Announced,
		)
		assert.Equal(
			t,
			time.Date(2027, time.February, 1, 0, 0, 0, 0, time.UTC),
			inferenceModels[1].Deprecation.UnavailableAfter,
		)
		assert.NotNil(t, inferenceModels[0].Prices.Unbatched.Cached)
		assert.NotNil(t, inferenceModels[0].Prices.Unbatched.Input)
		assert.NotNil(t, inferenceModels[0].Prices.Unbatched.Output)
		assert.Nil(t, inferenceModels[0].Prices.Unbatched.Hours)
		assert.Nil(t, inferenceModels[0].Prices.Batched.Cached)
		assert.Nil(t, inferenceModels[0].Prices.Batched.Input)
		assert.Nil(t, inferenceModels[0].Prices.Batched.Output)
		assert.Nil(t, inferenceModels[0].Prices.Batched.Hours)
		assert.Equal(t, "0.2500", inferenceModels[0].Prices.Unbatched.Input.Net)
		assert.Equal(t, "0.2975", inferenceModels[0].Prices.Unbatched.Input.Gross)
		assert.Equal(t, "0.0500", inferenceModels[0].Prices.Unbatched.Cached.Net)
		assert.Equal(t, "0.0595", inferenceModels[0].Prices.Unbatched.Cached.Gross)
		assert.Equal(t, "0.6000", inferenceModels[0].Prices.Unbatched.Output.Net)
		assert.Equal(t, "0.7140", inferenceModels[0].Prices.Unbatched.Output.Gross)
	})

	t.Run("List (with error)", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_models?page=1&per_page=10",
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

		opts := InferenceModelListOpts{}
		opts.Page = 1
		opts.PerPage = 10
		_, _, err := client.InferenceModel.List(ctx, opts)
		require.Error(t, err)
	})
}

func TestInferenceModelClientAll(t *testing.T) {
	t.Run("All", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_models?page=1&per_page=50",
				Status: 200,
				JSONRaw: `{
				"inference_models": [
					{ "id": 1 },
					{ "id": 2 },
					{ "id": 3 }
				],
				"meta": {"pagination": {"page": 1, "last_page": 1, "per_page": 50, "next_page": null, "previous_page": null, "total_entries": 3}}
			}`,
			},
		})

		inferenceModels, err := client.InferenceModel.All(ctx)
		require.NoError(t, err, "fetching all inference models failed")
		assert.Len(t, inferenceModels, 3, "expected 3 inference models")
		assert.Equal(t, int64(1), inferenceModels[0].ID)
		assert.Equal(t, int64(2), inferenceModels[1].ID)
		assert.Equal(t, int64(3), inferenceModels[2].ID)
	})

	t.Run("AllWithOpts", func(t *testing.T) {
		ctx, server, client := makeTestUtils(t)

		server.Expect([]mockutil.Request{
			{
				Method: "GET", Path: "/inference_models?page=1&per_page=2",
				Status: 200,
				JSONRaw: `{
				"inference_models": [
					{ "id": 1 },
					{ "id": 2 }
				],
				"meta": {"pagination": {"page": 1, "last_page": 2, "per_page": 2, "next_page": 2, "previous_page": null, "total_entries": 3}}
			}`,
			},
			{
				Method: "GET", Path: "/inference_models?page=2&per_page=2",
				Status: 200,
				JSONRaw: `{
				"inference_models": [
					{ "id": 3 }
				],
				"meta": {"pagination": {"page": 2, "last_page": 2, "per_page": 2, "next_page": null, "previous_page": 1, "total_entries": 3}}
			}`,
			},
		})

		inferenceModels, err := client.InferenceModel.AllWithOpts(ctx, InferenceModelListOpts{
			ListOpts: ListOpts{PerPage: 2},
		})
		require.NoError(t, err, "fetching all inference models failed")
		assert.Len(t, inferenceModels, 3, "expected 3 inference models")
		assert.Equal(t, int64(1), inferenceModels[0].ID)
		assert.Equal(t, int64(2), inferenceModels[1].ID)
		assert.Equal(t, int64(3), inferenceModels[2].ID)
	})
}
