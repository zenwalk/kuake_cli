package main

import (
	"errors"
	"testing"

	"github.com/zhangjingwei/kuake_cli/sdk"
)

type fakeDownloadURLClient struct {
	gotFID string
	url    string
	err    error
}

type fakeDownloadFileClient struct {
	fakeDownloadURLClient
	destPath string
}

func (client *fakeDownloadFileClient) DownloadFile(
	fid, destPath, fileName string,
	progressCallback func(*sdk.DownloadProgress),
) error {
	client.gotFID = fid
	client.destPath = destPath
	return client.err
}

func (client *fakeDownloadURLClient) GetDownloadURL(fid string) (string, error) {
	client.gotFID = fid
	return client.url, client.err
}

func TestGetDownloadURLByFIDCallsDirectAPI(t *testing.T) {
	client := &fakeDownloadURLClient{url: "https://example.test/download"}

	result := getDownloadURLByFID(client, "  file-fid  ")

	if !result.Success {
		t.Fatalf("expected success, got %#v", result)
	}
	if client.gotFID != "file-fid" {
		t.Fatalf("GetDownloadURL called with %q", client.gotFID)
	}
	if result.Data["fid"] != "file-fid" {
		t.Fatalf("result fid = %v", result.Data["fid"])
	}
	if result.Data["download_url"] != client.url {
		t.Fatalf("result download_url = %v", result.Data["download_url"])
	}
}

func TestGetDownloadURLByFIDRejectsEmptyFID(t *testing.T) {
	client := &fakeDownloadURLClient{}

	result := getDownloadURLByFID(client, "  ")

	if result.Success || result.Code != "INVALID_FID" {
		t.Fatalf("expected INVALID_FID, got %#v", result)
	}
	if client.gotFID != "" {
		t.Fatal("GetDownloadURL should not be called")
	}
}

func TestGetDownloadURLByFIDReturnsAPIError(t *testing.T) {
	client := &fakeDownloadURLClient{err: errors.New("request failed")}

	result := getDownloadURLByFID(client, "file-fid")

	if result.Success || result.Code != "DOWNLOAD_URL_ERROR" {
		t.Fatalf("expected DOWNLOAD_URL_ERROR, got %#v", result)
	}
}

func TestDownloadFileByFIDCallsDirectDownload(t *testing.T) {
	client := &fakeDownloadFileClient{}

	result := downloadFileByFID(client, "file-fid", "/tmp/piece")

	if !result.Success {
		t.Fatalf("expected success, got %#v", result)
	}
	if client.gotFID != "file-fid" || client.destPath != "/tmp/piece" {
		t.Fatalf("download called with fid=%q dest=%q", client.gotFID, client.destPath)
	}
}
