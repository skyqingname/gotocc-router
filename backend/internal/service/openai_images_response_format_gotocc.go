package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime"
	"mime/multipart"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// GPT image models answer with base64 and nothing else. The provider's own
// Images endpoint rejects response_format for them ("Unknown parameter"), while
// the gateway's OAuth route accepts it and answers response_format=url with a
// data URL. The API-key route follows the same contract: response_format stays
// between the client and the gateway, and the same request gets the same answer
// whichever account of the group serves it.

// openAIImagesProviderRequestBody removes response_format from a GPT image
// request that goes to the provider's own endpoint. Requests to relay sites
// keep the field: those sites decide their answer format from it.
func openAIImagesProviderRequestBody(ctx context.Context, account *Account, parsed *OpenAIImagesRequest, model string, body []byte, contentType string) ([]byte, string, error) {
	if !IsGPTImageGenerationModel(model) || !bytes.Contains(body, []byte("response_format")) {
		return body, contentType, nil
	}
	owner, err := requestCredentialAccount(ctx, account)
	if err != nil {
		return nil, "", err
	}
	if !isOfficialOpenAIModelsBaseURL(owner.GetOpenAIBaseURL()) {
		return body, contentType, nil
	}
	if parsed.Multipart {
		return dropOpenAIImagesMultipartField(body, contentType, "response_format")
	}
	body, err = sjson.DeleteBytes(body, "response_format")
	return body, contentType, err
}

// openAIImagesClientResponseBody answers response_format=url for every image
// the upstream returned as base64 only. An image that already carries the
// upstream's URL goes back as it came.
func openAIImagesClientResponseBody(parsed *OpenAIImagesRequest, body []byte) []byte {
	if parsed.ResponseFormat != "url" {
		return body
	}
	for i, item := range gjson.GetBytes(body, "data").Array() {
		if item.Get("url").String() != "" {
			continue
		}
		format := item.Get("output_format").String()
		if format == "" {
			format = gjson.GetBytes(body, "output_format").String()
		}
		if format == "" {
			format = parsed.OutputFormat
		}
		body = codexDirectImageURL(body, fmt.Sprintf("data.%d.", i), format)
	}
	return body
}

func dropOpenAIImagesMultipartField(body []byte, contentType, field string) ([]byte, string, error) {
	_, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		return nil, "", fmt.Errorf("parse multipart content-type: %w", err)
	}
	reader := multipart.NewReader(bytes.NewReader(body), params["boundary"])
	var buffer bytes.Buffer
	buffer.Grow(len(body))
	writer := multipart.NewWriter(&buffer)
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, "", fmt.Errorf("read multipart body: %w", err)
		}
		if part.FormName() == field && part.FileName() == "" {
			continue
		}
		target, err := writer.CreatePart(cloneMultipartHeader(part.Header))
		if err != nil {
			return nil, "", fmt.Errorf("create multipart part: %w", err)
		}
		if _, err := io.Copy(target, part); err != nil {
			return nil, "", fmt.Errorf("copy multipart part: %w", err)
		}
	}
	if err := writer.Close(); err != nil {
		return nil, "", fmt.Errorf("finalize multipart body: %w", err)
	}
	return buffer.Bytes(), writer.FormDataContentType(), nil
}
