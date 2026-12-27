// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: wechat-channels/model
// +----------------------------------------------------------------------
package wechatchannels

import "encoding/json"

// Input is the JSON input accepted by the 视频号 publish workflow.
type Input struct {
	// Video is the local path to the video file. Required.
	Video string `json:"video"`
	// Cover is the local path to an optional cover image.
	Cover string `json:"cover,omitempty"`
	// Title is the short title shown by 视频号助手.
	Title string `json:"title"`
	// Description is the optional video description. If empty, Title is used.
	Description string `json:"description,omitempty"`
	// Topics are appended to Description as #hashtags.
	Topics []string `json:"topics,omitempty"`
	// DryRun fills the publish form without clicking 发表.
	DryRun bool `json:"dry_run,omitempty"`
}

// Output describes the result of one publish attempt.
type Output struct {
	Published bool     `json:"published"`
	DryRun    bool     `json:"dry_run"`
	FinalURL  string   `json:"final_url"`
	Title     string   `json:"title"`
	Topics    []string `json:"topics,omitempty"`
}

var inputSchema = json.RawMessage(`{
  "type": "object",
  "additionalProperties": false,
  "required": ["video", "title"],
  "properties": {
    "video": {"type": "string", "minLength": 1, "description": "Local video file path"},
    "cover": {"type": "string", "description": "Optional local cover image path"},
    "title": {"type": "string", "minLength": 1, "description": "Short title"},
    "description": {"type": "string", "description": "Optional video description; defaults to title"},
    "topics": {
      "type": "array",
      "items": {"type": "string", "minLength": 1},
      "description": "Hashtags appended to the description"
    },
    "dry_run": {"type": "boolean", "description": "Fill the form without publishing"}
  }
}`)
