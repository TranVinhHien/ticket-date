package services

import (
	"bytes"
	"context"
	"testing"

	"github.com/TranVinhHien/ticket-date/be/user-service/internal/handlers/dto"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type fakeS3Client struct {
	lastInput *s3.PutObjectInput
	err       error
}

func (f *fakeS3Client) PutObject(_ context.Context, params *s3.PutObjectInput, _ ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
	f.lastInput = params
	if f.err != nil {
		return nil, f.err
	}
	return &s3.PutObjectOutput{}, nil
}

func TestUploadServiceUploadImageContract(t *testing.T) {
	fake := &fakeS3Client{}
	s := &UploadService{
		s3Client:   fake,
		bucketName: "test-bucket",
		region:     "ap-southeast-1",
	}
	got, err := s.UploadImage(context.Background(), dto.UploadImageInput{File: bytes.NewReader([]byte("image")), ObjectKey: "x.png"})
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("nil response")
	}
	expectedURL := "https://test-bucket.s3.ap-southeast-1.amazonaws.com/x.png"
	if got.URL != expectedURL {
		t.Fatalf("expected URL %q, got %q", expectedURL, got.URL)
	}
	if fake.lastInput == nil || aws.ToString(fake.lastInput.Bucket) != "test-bucket" || aws.ToString(fake.lastInput.Key) != "x.png" {
		t.Fatalf("unexpected PutObject input: %+v", fake.lastInput)
	}
}
