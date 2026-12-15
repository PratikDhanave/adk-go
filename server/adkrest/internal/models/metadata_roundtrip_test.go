// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package models_test

import (
	"testing"

	"google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/server/adkrest/internal/models"
	"google.golang.org/adk/v2/session"
)

func TestEventRoundTripPreservesCustomMetadata(t *testing.T) {
	ev := session.Event{
		ID:     "e1",
		Author: "agent",
		LLMResponse: model.LLMResponse{
			CustomMetadata: map[string]any{"key": "value"},
		},
	}

	back := models.ToSessionEvent(models.FromSessionEvent(ev))

	if back.LLMResponse.CustomMetadata == nil || back.LLMResponse.CustomMetadata["key"] != "value" {
		t.Errorf("CustomMetadata = %v, want map with key=value", back.LLMResponse.CustomMetadata)
	}
}
