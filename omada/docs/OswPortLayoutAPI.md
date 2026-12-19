# OswPortLayoutAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetOswPortLayoutVO**](OswPortLayoutAPI.md#getoswportlayoutvo) | **Get** /openapi/v1/{omadacId}/port/layout | Get all OSW port layout



## GetOswPortLayoutVO

> OperationResponseOswPortLayoutVO GetOswPortLayoutVO(ctx, omadacId).Execute()

Get all OSW port layout



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OswPortLayoutAPI.GetOswPortLayoutVO(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OswPortLayoutAPI.GetOswPortLayoutVO``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOswPortLayoutVO`: OperationResponseOswPortLayoutVO
	fmt.Fprintf(os.Stdout, "Response from `OswPortLayoutAPI.GetOswPortLayoutVO`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOswPortLayoutVORequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseOswPortLayoutVO**](OperationResponseOswPortLayoutVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

