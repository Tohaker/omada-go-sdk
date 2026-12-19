# CertificateProfileAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateCertProfile1**](CertificateProfileAPI.md#createcertprofile1) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/setting/profiles/cert-profiles | Create a new certificate profile
[**DeleteCertProfile1**](CertificateProfileAPI.md#deletecertprofile1) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/setting/profiles/cert-profiles/{certId} | Delete an exist certificate profile
[**DeleteCertProfileFile**](CertificateProfileAPI.md#deletecertprofilefile) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/setting/profiles/cert-profiles/delete-file | Delete an exist certificate profile file
[**DeleteCertProfileFile2**](CertificateProfileAPI.md#deletecertprofilefile2) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/setting/profiles/cert-profiles/delete-file/{fileId} | Delete an exist certificate profile file by id in url
[**DeleteCertProfileFileById**](CertificateProfileAPI.md#deletecertprofilefilebyid) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/setting/profiles/cert-profiles/files | Delete an exist certificate profile file
[**GetAllCertProfile**](CertificateProfileAPI.md#getallcertprofile) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/setting/profiles/all-cert-profiles | Get certificate profile list
[**GetCertProfileDetail1**](CertificateProfileAPI.md#getcertprofiledetail1) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/setting/profiles/cert-profiles/{certId} | Get a certificate profile detail
[**GetGridCertProfile1**](CertificateProfileAPI.md#getgridcertprofile1) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/setting/profiles/cert-profiles | Get grid certificate profile list
[**ModifyCertProfile1**](CertificateProfileAPI.md#modifycertprofile1) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/setting/profiles/cert-profiles/{certId} | Modify an exist certificate profile
[**UploadCaCertFile1**](CertificateProfileAPI.md#uploadcacertfile1) | **Post** /openapi/v1/{omadacId}/files/sites/{siteId}/setting/profiles/cert-profiles/ca-cert | Upload CA profile file
[**UploadClientCertFile1**](CertificateProfileAPI.md#uploadclientcertfile1) | **Post** /openapi/v1/{omadacId}/files/sites/{siteId}/setting/profiles/cert-profiles/client-cert | Upload client certificate profile file
[**UploadClientPrivateKeyFile1**](CertificateProfileAPI.md#uploadclientprivatekeyfile1) | **Post** /openapi/v1/{omadacId}/files/sites/{siteId}/setting/profiles/cert-profiles/client-private-key | Upload client private key file



## CreateCertProfile1

> OperationResponseWithoutResult CreateCertProfile1(ctx, omadacId, siteId).CertProfileRequestOpenApiVO(certProfileRequestOpenApiVO).Execute()

Create a new certificate profile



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
	siteId := "siteId_example" // string | Site ID
	certProfileRequestOpenApiVO := *openapiclient.NewCertProfileRequestOpenApiVO(int32(123), "Name_example", int32(123)) // CertProfileRequestOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CertificateProfileAPI.CreateCertProfile1(context.Background(), omadacId, siteId).CertProfileRequestOpenApiVO(certProfileRequestOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CertificateProfileAPI.CreateCertProfile1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateCertProfile1`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `CertificateProfileAPI.CreateCertProfile1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateCertProfile1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **certProfileRequestOpenApiVO** | [**CertProfileRequestOpenApiVO**](CertProfileRequestOpenApiVO.md) |  | 

### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteCertProfile1

> OperationResponseDeleteCertOpenApiVO DeleteCertProfile1(ctx, omadacId, siteId, certId).Execute()

Delete an exist certificate profile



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
	siteId := "siteId_example" // string | Site ID
	certId := "certId_example" // string | Certificate profile ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CertificateProfileAPI.DeleteCertProfile1(context.Background(), omadacId, siteId, certId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CertificateProfileAPI.DeleteCertProfile1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteCertProfile1`: OperationResponseDeleteCertOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `CertificateProfileAPI.DeleteCertProfile1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**certId** | **string** | Certificate profile ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteCertProfile1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseDeleteCertOpenApiVO**](OperationResponseDeleteCertOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteCertProfileFile

> OperationResponseWithoutResult DeleteCertProfileFile(ctx, omadacId, siteId).CertProfileFileIdVO(certProfileFileIdVO).Execute()

Delete an exist certificate profile file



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
	siteId := "siteId_example" // string | Site ID
	certProfileFileIdVO := *openapiclient.NewCertProfileFileIdVO() // CertProfileFileIdVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CertificateProfileAPI.DeleteCertProfileFile(context.Background(), omadacId, siteId).CertProfileFileIdVO(certProfileFileIdVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CertificateProfileAPI.DeleteCertProfileFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteCertProfileFile`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `CertificateProfileAPI.DeleteCertProfileFile`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteCertProfileFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **certProfileFileIdVO** | [**CertProfileFileIdVO**](CertProfileFileIdVO.md) |  | 

### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteCertProfileFile2

> OperationResponseWithoutResult DeleteCertProfileFile2(ctx, omadacId, siteId, fileId).Execute()

Delete an exist certificate profile file by id in url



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
	siteId := "siteId_example" // string | Site ID
	fileId := "fileId_example" // string | Cert profile file ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CertificateProfileAPI.DeleteCertProfileFile2(context.Background(), omadacId, siteId, fileId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CertificateProfileAPI.DeleteCertProfileFile2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteCertProfileFile2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `CertificateProfileAPI.DeleteCertProfileFile2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**fileId** | **string** | Cert profile file ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteCertProfileFile2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteCertProfileFileById

> OperationResponseWithoutResult DeleteCertProfileFileById(ctx, omadacId, siteId).FileId(fileId).Execute()

Delete an exist certificate profile file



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
	siteId := "siteId_example" // string | Site ID
	fileId := "fileId_example" // string | Cert profile file ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CertificateProfileAPI.DeleteCertProfileFileById(context.Background(), omadacId, siteId).FileId(fileId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CertificateProfileAPI.DeleteCertProfileFileById``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteCertProfileFileById`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `CertificateProfileAPI.DeleteCertProfileFileById`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteCertProfileFileByIdRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **fileId** | **string** | Cert profile file ID | 

### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAllCertProfile

> OperationResponseCertProfileOpenApiVO GetAllCertProfile(ctx, omadacId, siteId).Execute()

Get certificate profile list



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
	siteId := "siteId_example" // string | Site ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CertificateProfileAPI.GetAllCertProfile(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CertificateProfileAPI.GetAllCertProfile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAllCertProfile`: OperationResponseCertProfileOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `CertificateProfileAPI.GetAllCertProfile`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAllCertProfileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseCertProfileOpenApiVO**](OperationResponseCertProfileOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCertProfileDetail1

> OperationResponseCertProfileDetailOpenApiVO GetCertProfileDetail1(ctx, omadacId, siteId, certId).Execute()

Get a certificate profile detail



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
	siteId := "siteId_example" // string | Site ID
	certId := "certId_example" // string | Certificate profile ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CertificateProfileAPI.GetCertProfileDetail1(context.Background(), omadacId, siteId, certId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CertificateProfileAPI.GetCertProfileDetail1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCertProfileDetail1`: OperationResponseCertProfileDetailOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `CertificateProfileAPI.GetCertProfileDetail1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**certId** | **string** | Certificate profile ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCertProfileDetail1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseCertProfileDetailOpenApiVO**](OperationResponseCertProfileDetailOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridCertProfile1

> OperationResponseCertGridVOCertProfileOpenApiVO GetGridCertProfile1(ctx, omadacId, siteId).Page(page).PageSize(pageSize).FiltersType(filtersType).FiltersStatus(filtersStatus).SearchKey(searchKey).Execute()

Get grid certificate profile list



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
	siteId := "siteId_example" // string | Site ID
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)
	filtersType := int32(56) // int32 | Filter query parameters, support field type, it should be a value as follows: 0: CA Cert; 1: Client Cert. (optional)
	filtersStatus := int32(56) // int32 | Filter query parameters, support field status, it should be a value as follows: 0: Normal; 1: Expired Soon; 2: Expired (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field Name (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CertificateProfileAPI.GetGridCertProfile1(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).FiltersType(filtersType).FiltersStatus(filtersStatus).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CertificateProfileAPI.GetGridCertProfile1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridCertProfile1`: OperationResponseCertGridVOCertProfileOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `CertificateProfileAPI.GetGridCertProfile1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridCertProfile1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **filtersType** | **int32** | Filter query parameters, support field type, it should be a value as follows: 0: CA Cert; 1: Client Cert. | 
 **filtersStatus** | **int32** | Filter query parameters, support field status, it should be a value as follows: 0: Normal; 1: Expired Soon; 2: Expired | 
 **searchKey** | **string** | Fuzzy query parameters, support field Name | 

### Return type

[**OperationResponseCertGridVOCertProfileOpenApiVO**](OperationResponseCertGridVOCertProfileOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifyCertProfile1

> OperationResponseWithoutResult ModifyCertProfile1(ctx, omadacId, siteId, certId).CertProfileRequestOpenApiVO(certProfileRequestOpenApiVO).Execute()

Modify an exist certificate profile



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
	siteId := "siteId_example" // string | Site ID
	certId := "certId_example" // string | Certificate profile ID
	certProfileRequestOpenApiVO := *openapiclient.NewCertProfileRequestOpenApiVO(int32(123), "Name_example", int32(123)) // CertProfileRequestOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CertificateProfileAPI.ModifyCertProfile1(context.Background(), omadacId, siteId, certId).CertProfileRequestOpenApiVO(certProfileRequestOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CertificateProfileAPI.ModifyCertProfile1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyCertProfile1`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `CertificateProfileAPI.ModifyCertProfile1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**certId** | **string** | Certificate profile ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyCertProfile1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **certProfileRequestOpenApiVO** | [**CertProfileRequestOpenApiVO**](CertProfileRequestOpenApiVO.md) |  | 

### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UploadCaCertFile1

> OperationResponseUploadCertResponseOpenApiVO UploadCaCertFile1(ctx, omadacId, siteId).Data(data).File(file).Execute()

Upload CA profile file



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
	siteId := "siteId_example" // string | Site ID
	data := "data_example" // string | Certificate profile file name
	file := os.NewFile(1234, "some_file") // *os.File | Certificate profile file

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CertificateProfileAPI.UploadCaCertFile1(context.Background(), omadacId, siteId).Data(data).File(file).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CertificateProfileAPI.UploadCaCertFile1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UploadCaCertFile1`: OperationResponseUploadCertResponseOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `CertificateProfileAPI.UploadCaCertFile1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUploadCaCertFile1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **data** | **string** | Certificate profile file name | 
 **file** | ***os.File** | Certificate profile file | 

### Return type

[**OperationResponseUploadCertResponseOpenApiVO**](OperationResponseUploadCertResponseOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UploadClientCertFile1

> OperationResponseUploadCertResponseOpenApiVO UploadClientCertFile1(ctx, omadacId, siteId).Data(data).File(file).Execute()

Upload client certificate profile file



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
	siteId := "siteId_example" // string | Site ID
	data := "data_example" // string | Certificate profile file name
	file := os.NewFile(1234, "some_file") // *os.File | Certificate profile file

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CertificateProfileAPI.UploadClientCertFile1(context.Background(), omadacId, siteId).Data(data).File(file).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CertificateProfileAPI.UploadClientCertFile1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UploadClientCertFile1`: OperationResponseUploadCertResponseOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `CertificateProfileAPI.UploadClientCertFile1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUploadClientCertFile1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **data** | **string** | Certificate profile file name | 
 **file** | ***os.File** | Certificate profile file | 

### Return type

[**OperationResponseUploadCertResponseOpenApiVO**](OperationResponseUploadCertResponseOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UploadClientPrivateKeyFile1

> OperationResponseUploadCertResponseOpenApiVO UploadClientPrivateKeyFile1(ctx, omadacId, siteId).Data(data).File(file).Execute()

Upload client private key file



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
	siteId := "siteId_example" // string | Site ID
	data := "data_example" // string | Certificate profile file name
	file := os.NewFile(1234, "some_file") // *os.File | Certificate profile file

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CertificateProfileAPI.UploadClientPrivateKeyFile1(context.Background(), omadacId, siteId).Data(data).File(file).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CertificateProfileAPI.UploadClientPrivateKeyFile1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UploadClientPrivateKeyFile1`: OperationResponseUploadCertResponseOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `CertificateProfileAPI.UploadClientPrivateKeyFile1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUploadClientPrivateKeyFile1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **data** | **string** | Certificate profile file name | 
 **file** | ***os.File** | Certificate profile file | 

### Return type

[**OperationResponseUploadCertResponseOpenApiVO**](OperationResponseUploadCertResponseOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

