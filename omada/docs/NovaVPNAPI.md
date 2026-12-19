# NovaVPNAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**BatchDeleteInvitations**](NovaVPNAPI.md#batchdeleteinvitations) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/vpn/nova-vpn/invitation/batch-delete | Batch delete existing Nova VPN invitations
[**BatchInviteByEmailV2**](NovaVPNAPI.md#batchinvitebyemailv2) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/vpn/nova-vpn/share | Invite users via emails
[**GenerateInvitationV2**](NovaVPNAPI.md#generateinvitationv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/vpn/nova-vpn/invitation | Get invitation
[**GetAccessControlV2**](NovaVPNAPI.md#getaccesscontrolv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/vpn/nova-vpn/access-control | Get Nova VPN status
[**GetClientList**](NovaVPNAPI.md#getclientlist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/vpn/novaVpn/clients | Query client list
[**GetClientListV2**](NovaVPNAPI.md#getclientlistv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/vpn/nova-vpn/clients | Query client list
[**GetInvitationListV2**](NovaVPNAPI.md#getinvitationlistv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/vpn/nova-vpn/invitation/pending | Query invitation list
[**GetNovaVpnStatusV2**](NovaVPNAPI.md#getnovavpnstatusv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/vpn/nova-vpn | Get Nova VPN status
[**ModifyAccessControlV2**](NovaVPNAPI.md#modifyaccesscontrolv2) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/vpn/nova-vpn/access-control | Modify access control
[**ModifyNovaVpnStatusV2**](NovaVPNAPI.md#modifynovavpnstatusv2) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/vpn/nova-vpn | Modify Nova VPN status
[**OperateClientV2**](NovaVPNAPI.md#operateclientv2) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/vpn/nova-vpn/clients | Operate client



## BatchDeleteInvitations

> OperationResponseWithoutResult BatchDeleteInvitations(ctx, omadacId, siteId).BatchDeleteInvitationVO(batchDeleteInvitationVO).Execute()

Batch delete existing Nova VPN invitations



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
	batchDeleteInvitationVO := *openapiclient.NewBatchDeleteInvitationVO() // BatchDeleteInvitationVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NovaVPNAPI.BatchDeleteInvitations(context.Background(), omadacId, siteId).BatchDeleteInvitationVO(batchDeleteInvitationVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NovaVPNAPI.BatchDeleteInvitations``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchDeleteInvitations`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `NovaVPNAPI.BatchDeleteInvitations`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchDeleteInvitationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **batchDeleteInvitationVO** | [**BatchDeleteInvitationVO**](BatchDeleteInvitationVO.md) |  | 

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


## BatchInviteByEmailV2

> OperationResponseWithoutResult BatchInviteByEmailV2(ctx, omadacId, siteId).BatchInviteVO(batchInviteVO).Execute()

Invite users via emails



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
	batchInviteVO := *openapiclient.NewBatchInviteVO() // BatchInviteVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NovaVPNAPI.BatchInviteByEmailV2(context.Background(), omadacId, siteId).BatchInviteVO(batchInviteVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NovaVPNAPI.BatchInviteByEmailV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchInviteByEmailV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `NovaVPNAPI.BatchInviteByEmailV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchInviteByEmailV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **batchInviteVO** | [**BatchInviteVO**](BatchInviteVO.md) |  | 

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


## GenerateInvitationV2

> OperationResponseNovaVpnInvitationVO GenerateInvitationV2(ctx, omadacId, siteId).Execute()

Get invitation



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
	resp, r, err := apiClient.NovaVPNAPI.GenerateInvitationV2(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NovaVPNAPI.GenerateInvitationV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GenerateInvitationV2`: OperationResponseNovaVpnInvitationVO
	fmt.Fprintf(os.Stdout, "Response from `NovaVPNAPI.GenerateInvitationV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGenerateInvitationV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseNovaVpnInvitationVO**](OperationResponseNovaVpnInvitationVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAccessControlV2

> OperationResponseResourceControlVO GetAccessControlV2(ctx, omadacId, siteId).Execute()

Get Nova VPN status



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
	resp, r, err := apiClient.NovaVPNAPI.GetAccessControlV2(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NovaVPNAPI.GetAccessControlV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAccessControlV2`: OperationResponseResourceControlVO
	fmt.Fprintf(os.Stdout, "Response from `NovaVPNAPI.GetAccessControlV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAccessControlV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseResourceControlVO**](OperationResponseResourceControlVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetClientList

> OperationResponseGridVONovaVpnClientVO GetClientList(ctx, omadacId, siteId).Page(page).PageSize(pageSize).SortsJoinTime(sortsJoinTime).SortsUptime(sortsUptime).SortsLastSeen(sortsLastSeen).FiltersStatus(filtersStatus).SearchKey(searchKey).Execute()

Query client list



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
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)
	sortsJoinTime := "sortsJoinTime_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	sortsUptime := "sortsUptime_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	sortsLastSeen := "sortsLastSeen_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	filtersStatus := "filtersStatus_example" // string | Filter query parameters, support field  (optional)
	searchKey := "searchKey_example" // string | Fuzzy parameter to search Name (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NovaVPNAPI.GetClientList(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).SortsJoinTime(sortsJoinTime).SortsUptime(sortsUptime).SortsLastSeen(sortsLastSeen).FiltersStatus(filtersStatus).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NovaVPNAPI.GetClientList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetClientList`: OperationResponseGridVONovaVpnClientVO
	fmt.Fprintf(os.Stdout, "Response from `NovaVPNAPI.GetClientList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetClientListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **sortsJoinTime** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **sortsUptime** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **sortsLastSeen** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **filtersStatus** | **string** | Filter query parameters, support field  | 
 **searchKey** | **string** | Fuzzy parameter to search Name | 

### Return type

[**OperationResponseGridVONovaVpnClientVO**](OperationResponseGridVONovaVpnClientVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetClientListV2

> OperationResponseGridVONovaVpnClientVO GetClientListV2(ctx, omadacId, siteId).Page(page).PageSize(pageSize).SortsJoinTime(sortsJoinTime).SortsUptime(sortsUptime).SortsLastSeen(sortsLastSeen).FiltersStatus(filtersStatus).SearchKey(searchKey).Execute()

Query client list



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
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)
	sortsJoinTime := "sortsJoinTime_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	sortsUptime := "sortsUptime_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	sortsLastSeen := "sortsLastSeen_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	filtersStatus := "filtersStatus_example" // string | Filter query parameters, support field status. 0: disconnected; 1: connected. (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field name. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NovaVPNAPI.GetClientListV2(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).SortsJoinTime(sortsJoinTime).SortsUptime(sortsUptime).SortsLastSeen(sortsLastSeen).FiltersStatus(filtersStatus).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NovaVPNAPI.GetClientListV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetClientListV2`: OperationResponseGridVONovaVpnClientVO
	fmt.Fprintf(os.Stdout, "Response from `NovaVPNAPI.GetClientListV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetClientListV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **sortsJoinTime** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **sortsUptime** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **sortsLastSeen** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **filtersStatus** | **string** | Filter query parameters, support field status. 0: disconnected; 1: connected. | 
 **searchKey** | **string** | Fuzzy query parameters, support field name. | 

### Return type

[**OperationResponseGridVONovaVpnClientVO**](OperationResponseGridVONovaVpnClientVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetInvitationListV2

> OperationResponseGridVONovaVpnInvitationVO GetInvitationListV2(ctx, omadacId, siteId).SortsCtime(sortsCtime).SortsEtime(sortsEtime).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()

Query invitation list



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
	sortsCtime := "sortsCtime_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	sortsEtime := "sortsEtime_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field name. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NovaVPNAPI.GetInvitationListV2(context.Background(), omadacId, siteId).SortsCtime(sortsCtime).SortsEtime(sortsEtime).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NovaVPNAPI.GetInvitationListV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetInvitationListV2`: OperationResponseGridVONovaVpnInvitationVO
	fmt.Fprintf(os.Stdout, "Response from `NovaVPNAPI.GetInvitationListV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetInvitationListV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **sortsCtime** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **sortsEtime** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **searchKey** | **string** | Fuzzy query parameters, support field name. | 

### Return type

[**OperationResponseGridVONovaVpnInvitationVO**](OperationResponseGridVONovaVpnInvitationVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetNovaVpnStatusV2

> OperationResponseNovaStatusVO GetNovaVpnStatusV2(ctx, omadacId, siteId).Execute()

Get Nova VPN status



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
	resp, r, err := apiClient.NovaVPNAPI.GetNovaVpnStatusV2(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NovaVPNAPI.GetNovaVpnStatusV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetNovaVpnStatusV2`: OperationResponseNovaStatusVO
	fmt.Fprintf(os.Stdout, "Response from `NovaVPNAPI.GetNovaVpnStatusV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetNovaVpnStatusV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseNovaStatusVO**](OperationResponseNovaStatusVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifyAccessControlV2

> OperationResponseWithoutResult ModifyAccessControlV2(ctx, omadacId, siteId).ModifyResourceControlVO(modifyResourceControlVO).Execute()

Modify access control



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
	modifyResourceControlVO := *openapiclient.NewModifyResourceControlVO(false) // ModifyResourceControlVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NovaVPNAPI.ModifyAccessControlV2(context.Background(), omadacId, siteId).ModifyResourceControlVO(modifyResourceControlVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NovaVPNAPI.ModifyAccessControlV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyAccessControlV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `NovaVPNAPI.ModifyAccessControlV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyAccessControlV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **modifyResourceControlVO** | [**ModifyResourceControlVO**](ModifyResourceControlVO.md) |  | 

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


## ModifyNovaVpnStatusV2

> OperationResponseWithoutResult ModifyNovaVpnStatusV2(ctx, omadacId, siteId).NovaStatusVO(novaStatusVO).Execute()

Modify Nova VPN status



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
	novaStatusVO := *openapiclient.NewNovaStatusVO(false) // NovaStatusVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NovaVPNAPI.ModifyNovaVpnStatusV2(context.Background(), omadacId, siteId).NovaStatusVO(novaStatusVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NovaVPNAPI.ModifyNovaVpnStatusV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyNovaVpnStatusV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `NovaVPNAPI.ModifyNovaVpnStatusV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyNovaVpnStatusV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **novaStatusVO** | [**NovaStatusVO**](NovaStatusVO.md) |  | 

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


## OperateClientV2

> OperationResponseWithoutResult OperateClientV2(ctx, omadacId, siteId).BatchOperationClientVO(batchOperationClientVO).Execute()

Operate client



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
	batchOperationClientVO := *openapiclient.NewBatchOperationClientVO(int32(123)) // BatchOperationClientVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NovaVPNAPI.OperateClientV2(context.Background(), omadacId, siteId).BatchOperationClientVO(batchOperationClientVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NovaVPNAPI.OperateClientV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `OperateClientV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `NovaVPNAPI.OperateClientV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiOperateClientV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **batchOperationClientVO** | [**BatchOperationClientVO**](BatchOperationClientVO.md) |  | 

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

