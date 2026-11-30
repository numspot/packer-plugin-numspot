//go:build integration

package numspot

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

func getTestCredentials(t *testing.T) (clientID, clientSecret, spaceID, host string) {
	clientID = os.Getenv("NUMSPOT_CLIENT_ID")
	clientSecret = os.Getenv("NUMSPOT_CLIENT_SECRET")
	spaceID = os.Getenv("NUMSPOT_SPACE_ID")
	host = os.Getenv("NUMSPOT_HOST")

	if clientID == "" {
		t.Fatal("NUMSPOT_CLIENT_ID is not set")
	}
	if clientSecret == "" {
		t.Fatal("NUMSPOT_CLIENT_SECRET is not set")
	}
	if spaceID == "" {
		t.Fatal("NUMSPOT_SPACE_ID is not set")
	}
	if host == "" {
		t.Fatal("NUMSPOT_HOST is not set")
	}
	return
}

func parseSpaceIdForTest(spaceId string) SpaceId {
	var uuid SpaceId
	if err := uuid.UnmarshalText([]byte(spaceId)); err != nil {
		panic(fmt.Sprintf("Invalid space Id: %v", err))
	}
	return uuid
}

func TestIntegration_Authentication(t *testing.T) {
	clientID, clientSecret, spaceID, host := getTestCredentials(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := NewNumspotClient(ctx,
		WithHost(host),
		WithClientID(clientID),
		WithClientSecret(clientSecret),
		WithSpaceID(spaceID),
	)
	if err != nil {
		t.Fatalf("Failed to authenticate: %v", err)
	}

	if client == nil {
		t.Fatal("Expected client, got nil")
	}

	t.Logf("Successfully authenticated to %s", host)
	t.Logf("Token expires at: %v", client.AccessTokenExpiration)
}

func TestIntegration_ListImages(t *testing.T) {
	clientID, clientSecret, spaceID, host := getTestCredentials(t)

	ctx := context.Background()

	client, err := NewNumspotClient(ctx,
		WithHost(host),
		WithClientID(clientID),
		WithClientSecret(clientSecret),
		WithSpaceID(spaceID),
	)
	if err != nil {
		t.Fatalf("Failed to authenticate: %v", err)
	}

	apiClient, err := client.GetClient(ctx)
	if err != nil {
		t.Fatalf("Failed to get client: %v", err)
	}

	spaceUuid := parseSpaceIdForTest(spaceID)
	resp, err := apiClient.ReadImagesWithResponse(ctx, spaceUuid, nil)
	if err != nil {
		t.Fatalf("Failed to list images: %v", err)
	}

	if resp.JSON200 == nil {
		t.Fatalf("Expected images response, got status %d", resp.StatusCode())
	}

	images := resp.JSON200
	if images.Items == nil {
		t.Log("No images found")
		return
	}

	t.Logf("Found %d images", len(*images.Items))
	for i, img := range *images.Items {
		if i >= 10 {
			break
		}
		imageId := "<nil>"
		imageName := "<nil>"
		if img.Id != nil {
			imageId = *img.Id
		}
		if img.Name != nil {
			imageName = *img.Name
		}
		t.Logf("  Image: %s (%s)", imageId, imageName)
	}

	t.Logf("Found %d images", len(*images.Items))

	for i, img := range *images.Items {
		if i >= 5 {
			break
		}
		imageId := "<nil>"
		if img.Id != nil {
			imageId = *img.Id
		}
		t.Logf("  Image: %s", imageId)
	}
}

func TestIntegration_ListSubnets(t *testing.T) {
	clientID, clientSecret, spaceID, host := getTestCredentials(t)

	ctx := context.Background()

	client, err := NewNumspotClient(ctx,
		WithHost(host),
		WithClientID(clientID),
		WithClientSecret(clientSecret),
		WithSpaceID(spaceID),
	)
	if err != nil {
		t.Fatalf("Failed to authenticate: %v", err)
	}

	apiClient, err := client.GetClient(ctx)
	if err != nil {
		t.Fatalf("Failed to get client: %v", err)
	}

	spaceUuid := parseSpaceIdForTest(spaceID)
	resp, err := apiClient.ReadSubnetsWithResponse(ctx, spaceUuid, nil)
	if err != nil {
		t.Fatalf("Failed to list subnets: %v", err)
	}

	if resp.JSON200 == nil {
		t.Fatalf("Expected subnets response, got status %d", resp.StatusCode())
	}

	subnets := resp.JSON200
	if subnets.Items == nil {
		t.Log("No subnets found")
		return
	}

	t.Logf("Found %d subnets", len(*subnets.Items))
	for i, subnet := range *subnets.Items {
		if i >= 10 {
			break
		}
		subnetId := "<nil>"
		vpcId := "<nil>"
		if subnet.Id != nil {
			subnetId = *subnet.Id
		}
		if subnet.VpcId != nil {
			vpcId = *subnet.VpcId
		}
		t.Logf("  Subnet: %s, VpcId: %s", subnetId, vpcId)
	}
}

func TestIntegration_CreateAndDeleteKeypair(t *testing.T) {
	clientID, clientSecret, spaceID, host := getTestCredentials(t)

	ctx := context.Background()

	client, err := NewNumspotClient(ctx,
		WithHost(host),
		WithClientID(clientID),
		WithClientSecret(clientSecret),
		WithSpaceID(spaceID),
	)
	if err != nil {
		t.Fatalf("Failed to authenticate: %v", err)
	}

	apiClient, err := client.GetClient(ctx)
	if err != nil {
		t.Fatalf("Failed to get client: %v", err)
	}

	spaceUuid := parseSpaceIdForTest(spaceID)
	keypairName := fmt.Sprintf("pk-test-%d", time.Now().Unix())

	t.Logf("Creating keypair: %s", keypairName)

	createResp, err := apiClient.CreateKeypairWithResponse(
		ctx,
		spaceUuid,
		CreateKeypairJSONRequestBody{
			Name: keypairName,
		},
	)
	if err != nil {
		t.Fatalf("Failed to create keypair: %v", err)
	}

	if createResp.JSON201 == nil {
		t.Fatalf("Expected keypair creation response, got status %d", createResp.StatusCode())
	}

	keypair := createResp.JSON201
	if keypair.Name == nil {
		t.Fatal("Expected keypair name")
	}

	t.Logf("Created keypair: %s", *keypair.Name)

	if keypair.PrivateKey == nil || *keypair.PrivateKey == "" {
		t.Fatal("Expected private key to be returned")
	}
	t.Logf("Private key returned (length: %d)", len(*keypair.PrivateKey))

	// Cleanup
	defer func() {
		t.Logf("Cleaning up keypair: %s", keypairName)
		deleteResp, err := apiClient.DeleteKeypairWithResponse(ctx, spaceUuid, keypairName)
		if err != nil {
			t.Errorf("Failed to delete keypair: %v", err)
			return
		}
		if deleteResp.StatusCode() >= 400 {
			t.Errorf("Failed to delete keypair, status: %d", deleteResp.StatusCode())
			return
		}
		t.Logf("Deleted keypair: %s", keypairName)
	}()

	// Verify keypair exists
	readResp, err := apiClient.ReadKeypairsWithResponse(ctx, spaceUuid, &ReadKeypairsParams{
		KeypairNames: &[]string{keypairName},
	})
	if err != nil {
		t.Fatalf("Failed to read keypair: %v", err)
	}

	if readResp.JSON200 == nil || readResp.JSON200.Items == nil ||
		len(*readResp.JSON200.Items) == 0 {
		t.Fatal("Expected to find created keypair")
	}

	t.Logf("Verified keypair exists")
}
