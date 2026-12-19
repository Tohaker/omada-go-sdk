# ApplicationControlAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AddAssignRestriction**](ApplicationControlAPI.md#addassignrestriction) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/applicationControl/restrictions | Create new restriction assigned to lan network
[**AddAssignRestrictionV2**](ApplicationControlAPI.md#addassignrestrictionv2) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/application-control/restrictions | Create new restriction assigned to LAN network
[**AddFilter**](ApplicationControlAPI.md#addfilter) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/applicationControl/filters | Create new filter
[**AddFilterV2**](ApplicationControlAPI.md#addfilterv2) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/application-control/filters | Create new filter
[**AddRule**](ApplicationControlAPI.md#addrule) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/applicationControl/rules | Create new rule
[**AddRuleV2**](ApplicationControlAPI.md#addrulev2) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/application-control/rules | Create new rule
[**ClearDpiData**](ApplicationControlAPI.md#cleardpidata) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/stat/dpi | Clear DPI data
[**ClearDpiDataByPost**](ApplicationControlAPI.md#cleardpidatabypost) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stat/dpi | Clear DPI data
[**DeleteAssignRestrictions**](ApplicationControlAPI.md#deleteassignrestrictions) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/applicationControl/restrictions/{restrictionId} | Delete an existing restriction
[**DeleteAssignRestrictionsV2**](ApplicationControlAPI.md#deleteassignrestrictionsv2) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/application-control/restrictions/{restrictionId} | Delete an existing restriction
[**DeleteFilters**](ApplicationControlAPI.md#deletefilters) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/applicationControl/filters/{filterId} | Delete an existing filter
[**DeleteFiltersV2**](ApplicationControlAPI.md#deletefiltersv2) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/application-control/filters/{filterId} | Delete an existing filter
[**DeleteRules**](ApplicationControlAPI.md#deleterules) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/applicationControl/rules/{ruleId} | Delete an existing rule
[**DeleteRulesV2**](ApplicationControlAPI.md#deleterulesv2) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/application-control/rules/{ruleId} | Delete an existing rule
[**EditApplicationControlStatus**](ApplicationControlAPI.md#editapplicationcontrolstatus) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/applicationControl/status | Modify application control general settings
[**EditApplicationControlStatusV2**](ApplicationControlAPI.md#editapplicationcontrolstatusv2) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/application-control/status | Modify application control general settings
[**EditAssignRestrictions**](ApplicationControlAPI.md#editassignrestrictions) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/applicationControl/restrictions/{restrictionId} | Modify an existing restriction
[**EditAssignRestrictionsV2**](ApplicationControlAPI.md#editassignrestrictionsv2) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/application-control/restrictions/{restrictionId} | Modify an existing restriction
[**EditFilters**](ApplicationControlAPI.md#editfilters) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/applicationControl/filters/{filterId} | Modify an existing filter
[**EditFiltersV2**](ApplicationControlAPI.md#editfiltersv2) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/application-control/filters/{filterId} | Modify an existing filter
[**EditRule**](ApplicationControlAPI.md#editrule) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/applicationControl/rules/{ruleId} | Modify an existing rule
[**EditRulesV2**](ApplicationControlAPI.md#editrulesv2) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/application-control/rules/{ruleId} | Modify an existing rule
[**GetAllowApp**](ApplicationControlAPI.md#getallowapp) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/allowApp | Get allow app
[**GetAllowAppV2**](ApplicationControlAPI.md#getallowappv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/allow-app | Get allow app
[**GetApplicationControlStatus**](ApplicationControlAPI.md#getapplicationcontrolstatus) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/applicationControl/status | Get application control general settings
[**GetApplicationControlStatusV2**](ApplicationControlAPI.md#getapplicationcontrolstatusv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/application-control/status | Get application control general settings
[**GetApplicationControlTraffics**](ApplicationControlAPI.md#getapplicationcontroltraffics) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/applicationControl/traffics | Get top 10 application traffics
[**GetApplicationControlTrafficsV2**](ApplicationControlAPI.md#getapplicationcontroltrafficsv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/application-control/traffics | Get top 10 application traffics
[**GetApplicationTraffic**](ApplicationControlAPI.md#getapplicationtraffic) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/appTraffic | Get specific application
[**GetApplicationTrafficV2**](ApplicationControlAPI.md#getapplicationtrafficv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/app-traffic | Get specific application
[**GetApplications**](ApplicationControlAPI.md#getapplications) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/applicationControl/applications | Get application list
[**GetApplicationsV2**](ApplicationControlAPI.md#getapplicationsv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/application-control/applications | Get application list
[**GetAssignRestrictions**](ApplicationControlAPI.md#getassignrestrictions) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/applicationControl/restrictions | Get application control assigned restriction list
[**GetAssignRestrictionsV2**](ApplicationControlAPI.md#getassignrestrictionsv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/application-control/restrictions | Get application control assigned restriction list
[**GetBlockApp**](ApplicationControlAPI.md#getblockapp) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/blockApp | Get block app
[**GetBlockAppV2**](ApplicationControlAPI.md#getblockappv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/block-app | Get block app
[**GetCategoryAppInfo**](ApplicationControlAPI.md#getcategoryappinfo) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/categoryAppInfo/{familyId} | Get app traffic in specific category
[**GetCategoryAppInfoV2**](ApplicationControlAPI.md#getcategoryappinfov2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/category-app-info/{familyId} | Get app traffic in specific category
[**GetCategoryInfo**](ApplicationControlAPI.md#getcategoryinfo) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/categoryInfo | Get category info
[**GetCategoryInfoV2**](ApplicationControlAPI.md#getcategoryinfov2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/category-info | Get category info
[**GetCategoryUserInfo**](ApplicationControlAPI.md#getcategoryuserinfo) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/categoryUserInfo/{familyId} | Get client traffic in specific category
[**GetCategoryUserInfoV2**](ApplicationControlAPI.md#getcategoryuserinfov2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/category-user-info/{familyId} | Get client traffic in specific category
[**GetClientTraffic**](ApplicationControlAPI.md#getclienttraffic) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/clientTraffic | Get clients traffic
[**GetClientTrafficByGetV2**](ApplicationControlAPI.md#getclienttrafficbygetv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/client-traffic | Get clients traffic
[**GetClientTrafficByPostV2**](ApplicationControlAPI.md#getclienttrafficbypostv2) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/client-traffic | Query clients traffic
[**GetClientTrafficList**](ApplicationControlAPI.md#getclienttrafficlist) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stat/dpi/clients/trafficList | Get clients traffic list
[**GetClientTrafficListV2**](ApplicationControlAPI.md#getclienttrafficlistv2) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stat/dpi/clients/traffic-list | Query clients traffic list
[**GetClientTrafficV2**](ApplicationControlAPI.md#getclienttrafficv2) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/clientTraffic | Get clients traffic V2
[**GetFamilies**](ApplicationControlAPI.md#getfamilies) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/applicationControl/families | Get family list
[**GetFamiliesV2**](ApplicationControlAPI.md#getfamiliesv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/application-control/families | Get family list
[**GetFilters**](ApplicationControlAPI.md#getfilters) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/applicationControl/filters | Get filter list
[**GetFiltersV2**](ApplicationControlAPI.md#getfiltersv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/application-control/filters | Get filter list
[**GetMostActiveApplications**](ApplicationControlAPI.md#getmostactiveapplications) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/mostActiveAppTraffic | Get most active applications
[**GetMostActiveApplicationsV2**](ApplicationControlAPI.md#getmostactiveapplicationsv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/most-active-app-traffic | Get most active applications
[**GetRules**](ApplicationControlAPI.md#getrules) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/applicationControl/rules | Get rule list
[**GetRulesV2**](ApplicationControlAPI.md#getrulesv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/application-control/rules | Get rule list
[**GetSpecificAppInfo**](ApplicationControlAPI.md#getspecificappinfo) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/specificAppInfo/{applicationId} | Get client traffic in specific app
[**GetSpecificAppInfoV2**](ApplicationControlAPI.md#getspecificappinfov2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/specific-app-info/{applicationId} | Get client traffic in specific app
[**GetSpecificClientInfo**](ApplicationControlAPI.md#getspecificclientinfo) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/specificClientInfo/{clientMac} | Get app traffic in specific client
[**GetSpecificClientInfoV2**](ApplicationControlAPI.md#getspecificclientinfov2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dashboard/specific-client-info/{clientMac} | Get app traffic in specific client



## AddAssignRestriction

> OperationResponseRestrictionResultEntity AddAssignRestriction(ctx, omadacId, siteId).RestrictionEntity(restrictionEntity).Execute()

Create new restriction assigned to lan network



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
	restrictionEntity := *openapiclient.NewRestrictionEntity(int32(123), "NetworkName_example") // RestrictionEntity | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.AddAssignRestriction(context.Background(), omadacId, siteId).RestrictionEntity(restrictionEntity).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.AddAssignRestriction``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddAssignRestriction`: OperationResponseRestrictionResultEntity
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.AddAssignRestriction`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddAssignRestrictionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **restrictionEntity** | [**RestrictionEntity**](RestrictionEntity.md) |  | 

### Return type

[**OperationResponseRestrictionResultEntity**](OperationResponseRestrictionResultEntity.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AddAssignRestrictionV2

> OperationResponseRestrictionResultEntity AddAssignRestrictionV2(ctx, omadacId, siteId).RestrictionEntity(restrictionEntity).Execute()

Create new restriction assigned to LAN network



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
	restrictionEntity := *openapiclient.NewRestrictionEntity(int32(123), "NetworkName_example") // RestrictionEntity | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.AddAssignRestrictionV2(context.Background(), omadacId, siteId).RestrictionEntity(restrictionEntity).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.AddAssignRestrictionV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddAssignRestrictionV2`: OperationResponseRestrictionResultEntity
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.AddAssignRestrictionV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddAssignRestrictionV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **restrictionEntity** | [**RestrictionEntity**](RestrictionEntity.md) |  | 

### Return type

[**OperationResponseRestrictionResultEntity**](OperationResponseRestrictionResultEntity.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AddFilter

> OperationResponseFilterEntity AddFilter(ctx, omadacId, siteId).AddFilterEntity(addFilterEntity).Execute()

Create new filter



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
	addFilterEntity := *openapiclient.NewAddFilterEntity("FilterName_example", []int32{int32(123)}) // AddFilterEntity | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.AddFilter(context.Background(), omadacId, siteId).AddFilterEntity(addFilterEntity).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.AddFilter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddFilter`: OperationResponseFilterEntity
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.AddFilter`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddFilterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **addFilterEntity** | [**AddFilterEntity**](AddFilterEntity.md) |  | 

### Return type

[**OperationResponseFilterEntity**](OperationResponseFilterEntity.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AddFilterV2

> OperationResponseFilterEntity AddFilterV2(ctx, omadacId, siteId).AddFilterEntity(addFilterEntity).Execute()

Create new filter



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
	addFilterEntity := *openapiclient.NewAddFilterEntity("FilterName_example", []int32{int32(123)}) // AddFilterEntity | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.AddFilterV2(context.Background(), omadacId, siteId).AddFilterEntity(addFilterEntity).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.AddFilterV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddFilterV2`: OperationResponseFilterEntity
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.AddFilterV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddFilterV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **addFilterEntity** | [**AddFilterEntity**](AddFilterEntity.md) |  | 

### Return type

[**OperationResponseFilterEntity**](OperationResponseFilterEntity.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AddRule

> OperationResponseRuleResultEntity AddRule(ctx, omadacId, siteId).AddRuleEntity(addRuleEntity).Execute()

Create new rule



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
	addRuleEntity := *openapiclient.NewAddRuleEntity(false, "RuleName_example", "Schedule_example", "SelectType_example") // AddRuleEntity | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.AddRule(context.Background(), omadacId, siteId).AddRuleEntity(addRuleEntity).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.AddRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddRule`: OperationResponseRuleResultEntity
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.AddRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **addRuleEntity** | [**AddRuleEntity**](AddRuleEntity.md) |  | 

### Return type

[**OperationResponseRuleResultEntity**](OperationResponseRuleResultEntity.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AddRuleV2

> OperationResponseRuleResultEntity AddRuleV2(ctx, omadacId, siteId).AddRuleV2Entity(addRuleV2Entity).Execute()

Create new rule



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
	addRuleV2Entity := *openapiclient.NewAddRuleV2Entity(false, "RuleName_example", "Schedule_example", "SelectType_example") // AddRuleV2Entity | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.AddRuleV2(context.Background(), omadacId, siteId).AddRuleV2Entity(addRuleV2Entity).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.AddRuleV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddRuleV2`: OperationResponseRuleResultEntity
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.AddRuleV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddRuleV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **addRuleV2Entity** | [**AddRuleV2Entity**](AddRuleV2Entity.md) |  | 

### Return type

[**OperationResponseRuleResultEntity**](OperationResponseRuleResultEntity.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ClearDpiData

> OperationResponseListFamilyEntity ClearDpiData(ctx, omadacId, siteId).ClearDpiDataRequest(clearDpiDataRequest).Execute()

Clear DPI data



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
	clearDpiDataRequest := *openapiclient.NewClearDpiDataRequest(int64(123), int64(123)) // ClearDpiDataRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.ClearDpiData(context.Background(), omadacId, siteId).ClearDpiDataRequest(clearDpiDataRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.ClearDpiData``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ClearDpiData`: OperationResponseListFamilyEntity
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.ClearDpiData`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiClearDpiDataRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **clearDpiDataRequest** | [**ClearDpiDataRequest**](ClearDpiDataRequest.md) |  | 

### Return type

[**OperationResponseListFamilyEntity**](OperationResponseListFamilyEntity.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ClearDpiDataByPost

> OperationResponseWithoutResult ClearDpiDataByPost(ctx, omadacId, siteId).ClearDpiDataRequest(clearDpiDataRequest).Execute()

Clear DPI data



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
	clearDpiDataRequest := *openapiclient.NewClearDpiDataRequest(int64(123), int64(123)) // ClearDpiDataRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.ClearDpiDataByPost(context.Background(), omadacId, siteId).ClearDpiDataRequest(clearDpiDataRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.ClearDpiDataByPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ClearDpiDataByPost`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.ClearDpiDataByPost`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiClearDpiDataByPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **clearDpiDataRequest** | [**ClearDpiDataRequest**](ClearDpiDataRequest.md) |  | 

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


## DeleteAssignRestrictions

> OperationResponse DeleteAssignRestrictions(ctx, omadacId, siteId, restrictionId).Execute()

Delete an existing restriction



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
	restrictionId := "restrictionId_example" // string | Restriction ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.DeleteAssignRestrictions(context.Background(), omadacId, siteId, restrictionId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.DeleteAssignRestrictions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteAssignRestrictions`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.DeleteAssignRestrictions`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**restrictionId** | **string** | Restriction ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteAssignRestrictionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteAssignRestrictionsV2

> OperationResponseWithoutResult DeleteAssignRestrictionsV2(ctx, omadacId, siteId, restrictionId).Execute()

Delete an existing restriction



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
	restrictionId := "restrictionId_example" // string | Restriction ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.DeleteAssignRestrictionsV2(context.Background(), omadacId, siteId, restrictionId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.DeleteAssignRestrictionsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteAssignRestrictionsV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.DeleteAssignRestrictionsV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**restrictionId** | **string** | Restriction ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteAssignRestrictionsV2Request struct via the builder pattern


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


## DeleteFilters

> OperationResponse DeleteFilters(ctx, omadacId, siteId, filterId).Execute()

Delete an existing filter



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
	filterId := "filterId_example" // string | Filter ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.DeleteFilters(context.Background(), omadacId, siteId, filterId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.DeleteFilters``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteFilters`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.DeleteFilters`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**filterId** | **string** | Filter ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteFiltersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteFiltersV2

> OperationResponseWithoutResult DeleteFiltersV2(ctx, omadacId, siteId, filterId).Execute()

Delete an existing filter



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
	filterId := "filterId_example" // string | Filter ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.DeleteFiltersV2(context.Background(), omadacId, siteId, filterId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.DeleteFiltersV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteFiltersV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.DeleteFiltersV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**filterId** | **string** | Filter ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteFiltersV2Request struct via the builder pattern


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


## DeleteRules

> OperationResponse DeleteRules(ctx, omadacId, siteId, ruleId).Execute()

Delete an existing rule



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
	ruleId := "ruleId_example" // string | Rule ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.DeleteRules(context.Background(), omadacId, siteId, ruleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.DeleteRules``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteRules`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.DeleteRules`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**ruleId** | **string** | Rule ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteRulesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteRulesV2

> OperationResponseWithoutResult DeleteRulesV2(ctx, omadacId, siteId, ruleId).Execute()

Delete an existing rule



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
	ruleId := "ruleId_example" // string | Rule ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.DeleteRulesV2(context.Background(), omadacId, siteId, ruleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.DeleteRulesV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteRulesV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.DeleteRulesV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**ruleId** | **string** | Rule ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteRulesV2Request struct via the builder pattern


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


## EditApplicationControlStatus

> OperationResponse EditApplicationControlStatus(ctx, omadacId, siteId).DpiSettings(dpiSettings).Execute()

Modify application control general settings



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
	dpiSettings := *openapiclient.NewDpiSettings(false, false) // DpiSettings | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.EditApplicationControlStatus(context.Background(), omadacId, siteId).DpiSettings(dpiSettings).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.EditApplicationControlStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EditApplicationControlStatus`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.EditApplicationControlStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiEditApplicationControlStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **dpiSettings** | [**DpiSettings**](DpiSettings.md) |  | 

### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EditApplicationControlStatusV2

> OperationResponseWithoutResult EditApplicationControlStatusV2(ctx, omadacId, siteId).DpiSettings(dpiSettings).Execute()

Modify application control general settings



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
	dpiSettings := *openapiclient.NewDpiSettings(false, false) // DpiSettings | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.EditApplicationControlStatusV2(context.Background(), omadacId, siteId).DpiSettings(dpiSettings).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.EditApplicationControlStatusV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EditApplicationControlStatusV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.EditApplicationControlStatusV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiEditApplicationControlStatusV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **dpiSettings** | [**DpiSettings**](DpiSettings.md) |  | 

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


## EditAssignRestrictions

> OperationResponse EditAssignRestrictions(ctx, omadacId, siteId, restrictionId).RestrictionEntity(restrictionEntity).Execute()

Modify an existing restriction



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
	restrictionId := "restrictionId_example" // string | Restriction ID
	restrictionEntity := *openapiclient.NewRestrictionEntity(int32(123), "NetworkName_example") // RestrictionEntity | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.EditAssignRestrictions(context.Background(), omadacId, siteId, restrictionId).RestrictionEntity(restrictionEntity).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.EditAssignRestrictions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EditAssignRestrictions`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.EditAssignRestrictions`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**restrictionId** | **string** | Restriction ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiEditAssignRestrictionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **restrictionEntity** | [**RestrictionEntity**](RestrictionEntity.md) |  | 

### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EditAssignRestrictionsV2

> OperationResponseWithoutResult EditAssignRestrictionsV2(ctx, omadacId, siteId, restrictionId).RestrictionEntity(restrictionEntity).Execute()

Modify an existing restriction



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
	restrictionId := "restrictionId_example" // string | Restriction ID
	restrictionEntity := *openapiclient.NewRestrictionEntity(int32(123), "NetworkName_example") // RestrictionEntity | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.EditAssignRestrictionsV2(context.Background(), omadacId, siteId, restrictionId).RestrictionEntity(restrictionEntity).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.EditAssignRestrictionsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EditAssignRestrictionsV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.EditAssignRestrictionsV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**restrictionId** | **string** | Restriction ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiEditAssignRestrictionsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **restrictionEntity** | [**RestrictionEntity**](RestrictionEntity.md) |  | 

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


## EditFilters

> OperationResponse EditFilters(ctx, omadacId, siteId, filterId).EditFilterEntity(editFilterEntity).Execute()

Modify an existing filter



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
	filterId := "filterId_example" // string | Filter ID
	editFilterEntity := *openapiclient.NewEditFilterEntity("FilterName_example", []int32{int32(123)}) // EditFilterEntity | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.EditFilters(context.Background(), omadacId, siteId, filterId).EditFilterEntity(editFilterEntity).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.EditFilters``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EditFilters`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.EditFilters`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**filterId** | **string** | Filter ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiEditFiltersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **editFilterEntity** | [**EditFilterEntity**](EditFilterEntity.md) |  | 

### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EditFiltersV2

> OperationResponseWithoutResult EditFiltersV2(ctx, omadacId, siteId, filterId).EditFilterEntity(editFilterEntity).Execute()

Modify an existing filter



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
	filterId := "filterId_example" // string | Filter ID
	editFilterEntity := *openapiclient.NewEditFilterEntity("FilterName_example", []int32{int32(123)}) // EditFilterEntity | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.EditFiltersV2(context.Background(), omadacId, siteId, filterId).EditFilterEntity(editFilterEntity).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.EditFiltersV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EditFiltersV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.EditFiltersV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**filterId** | **string** | Filter ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiEditFiltersV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **editFilterEntity** | [**EditFilterEntity**](EditFilterEntity.md) |  | 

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


## EditRule

> OperationResponse EditRule(ctx, omadacId, siteId, ruleId).EditRuleEntity(editRuleEntity).Execute()

Modify an existing rule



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
	ruleId := "ruleId_example" // string | Rule ID
	editRuleEntity := *openapiclient.NewEditRuleEntity([]int32{int32(123)}, false, "RuleName_example", "Schedule_example") // EditRuleEntity | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.EditRule(context.Background(), omadacId, siteId, ruleId).EditRuleEntity(editRuleEntity).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.EditRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EditRule`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.EditRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**ruleId** | **string** | Rule ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiEditRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **editRuleEntity** | [**EditRuleEntity**](EditRuleEntity.md) |  | 

### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EditRulesV2

> OperationResponseWithoutResult EditRulesV2(ctx, omadacId, siteId, ruleId).EditRuleEntity(editRuleEntity).Execute()

Modify an existing rule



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
	ruleId := "ruleId_example" // string | Rule ID
	editRuleEntity := *openapiclient.NewEditRuleEntity([]int32{int32(123)}, false, "RuleName_example", "Schedule_example") // EditRuleEntity | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.EditRulesV2(context.Background(), omadacId, siteId, ruleId).EditRuleEntity(editRuleEntity).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.EditRulesV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EditRulesV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.EditRulesV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**ruleId** | **string** | Rule ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiEditRulesV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **editRuleEntity** | [**EditRuleEntity**](EditRuleEntity.md) |  | 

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


## GetAllowApp

> OperationResponseApplicationGridVOApplicationStatTraffic GetAllowApp(ctx, omadacId, siteId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()

Get allow app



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
	start := int64(789) // int64 | Start timestamp, in seconds, such as 1682000000
	end := int64(789) // int64 | End timestamp, in seconds, such as 1682000000
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1.
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetAllowApp(context.Background(), omadacId, siteId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetAllowApp``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAllowApp`: OperationResponseApplicationGridVOApplicationStatTraffic
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetAllowApp`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAllowAppRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **start** | **int64** | Start timestamp, in seconds, such as 1682000000 | 
 **end** | **int64** | End timestamp, in seconds, such as 1682000000 | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | 
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | 

### Return type

[**OperationResponseApplicationGridVOApplicationStatTraffic**](OperationResponseApplicationGridVOApplicationStatTraffic.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAllowAppV2

> OperationResponseApplicationGridVOApplicationStatTraffic GetAllowAppV2(ctx, omadacId, siteId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()

Get allow app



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
	start := int64(789) // int64 | Start timestamp, in seconds, such as 1682000000
	end := int64(789) // int64 | End timestamp, in seconds, such as 1682000000
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetAllowAppV2(context.Background(), omadacId, siteId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetAllowAppV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAllowAppV2`: OperationResponseApplicationGridVOApplicationStatTraffic
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetAllowAppV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAllowAppV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **start** | **int64** | Start timestamp, in seconds, such as 1682000000 | 
 **end** | **int64** | End timestamp, in seconds, such as 1682000000 | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseApplicationGridVOApplicationStatTraffic**](OperationResponseApplicationGridVOApplicationStatTraffic.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetApplicationControlStatus

> OperationResponseDpiSettings GetApplicationControlStatus(ctx, omadacId, siteId).Execute()

Get application control general settings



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
	resp, r, err := apiClient.ApplicationControlAPI.GetApplicationControlStatus(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetApplicationControlStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetApplicationControlStatus`: OperationResponseDpiSettings
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetApplicationControlStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetApplicationControlStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseDpiSettings**](OperationResponseDpiSettings.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetApplicationControlStatusV2

> OperationResponseDpiSettings GetApplicationControlStatusV2(ctx, omadacId, siteId).Execute()

Get application control general settings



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
	resp, r, err := apiClient.ApplicationControlAPI.GetApplicationControlStatusV2(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetApplicationControlStatusV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetApplicationControlStatusV2`: OperationResponseDpiSettings
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetApplicationControlStatusV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetApplicationControlStatusV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseDpiSettings**](OperationResponseDpiSettings.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetApplicationControlTraffics

> OperationResponseListTrafficOpenApiVO GetApplicationControlTraffics(ctx, omadacId, siteId).DateStart(dateStart).DateEnd(dateEnd).Execute()

Get top 10 application traffics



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
	dateStart := int64(789) // int64 | Date Start
	dateEnd := int64(789) // int64 | Date End

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetApplicationControlTraffics(context.Background(), omadacId, siteId).DateStart(dateStart).DateEnd(dateEnd).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetApplicationControlTraffics``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetApplicationControlTraffics`: OperationResponseListTrafficOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetApplicationControlTraffics`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetApplicationControlTrafficsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **dateStart** | **int64** | Date Start | 
 **dateEnd** | **int64** | Date End | 

### Return type

[**OperationResponseListTrafficOpenApiVO**](OperationResponseListTrafficOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetApplicationControlTrafficsV2

> OperationResponseListTrafficOpenApiVO GetApplicationControlTrafficsV2(ctx, omadacId, siteId).DateStart(dateStart).DateEnd(dateEnd).Execute()

Get top 10 application traffics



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
	dateStart := int64(789) // int64 | Date Start
	dateEnd := int64(789) // int64 | Date End

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetApplicationControlTrafficsV2(context.Background(), omadacId, siteId).DateStart(dateStart).DateEnd(dateEnd).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetApplicationControlTrafficsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetApplicationControlTrafficsV2`: OperationResponseListTrafficOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetApplicationControlTrafficsV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetApplicationControlTrafficsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **dateStart** | **int64** | Date Start | 
 **dateEnd** | **int64** | Date End | 

### Return type

[**OperationResponseListTrafficOpenApiVO**](OperationResponseListTrafficOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetApplicationTraffic

> OperationResponseApplicationTrafficWithClientCount GetApplicationTraffic(ctx, omadacId, siteId).Start(start).End(end).ApplicationId(applicationId).Execute()

Get specific application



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
	start := int64(789) // int64 | Start timestamp, in seconds, such as 1682000000
	end := int64(789) // int64 | End timestamp, in seconds, such as 1682000000
	applicationId := int32(56) // int32 | Application ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetApplicationTraffic(context.Background(), omadacId, siteId).Start(start).End(end).ApplicationId(applicationId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetApplicationTraffic``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetApplicationTraffic`: OperationResponseApplicationTrafficWithClientCount
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetApplicationTraffic`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetApplicationTrafficRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **start** | **int64** | Start timestamp, in seconds, such as 1682000000 | 
 **end** | **int64** | End timestamp, in seconds, such as 1682000000 | 
 **applicationId** | **int32** | Application ID | 

### Return type

[**OperationResponseApplicationTrafficWithClientCount**](OperationResponseApplicationTrafficWithClientCount.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetApplicationTrafficV2

> OperationResponseApplicationTrafficWithClientCount GetApplicationTrafficV2(ctx, omadacId, siteId).Start(start).End(end).ApplicationId(applicationId).Execute()

Get specific application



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
	start := int64(789) // int64 | Start timestamp, in seconds, such as 1682000000
	end := int64(789) // int64 | End timestamp, in seconds, such as 1682000000
	applicationId := int32(56) // int32 | Application ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetApplicationTrafficV2(context.Background(), omadacId, siteId).Start(start).End(end).ApplicationId(applicationId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetApplicationTrafficV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetApplicationTrafficV2`: OperationResponseApplicationTrafficWithClientCount
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetApplicationTrafficV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetApplicationTrafficV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **start** | **int64** | Start timestamp, in seconds, such as 1682000000 | 
 **end** | **int64** | End timestamp, in seconds, such as 1682000000 | 
 **applicationId** | **int32** | Application ID | 

### Return type

[**OperationResponseApplicationTrafficWithClientCount**](OperationResponseApplicationTrafficWithClientCount.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetApplications

> OperationResponseGridVOApplicationEntity GetApplications(ctx, omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).FiltersFamilyId(filtersFamilyId).Execute()

Get application list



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
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1.
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20.
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field application name (optional)
	filtersFamilyId := int32(56) // int32 | Filter query parameters, support field familyId (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetApplications(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).FiltersFamilyId(filtersFamilyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetApplications``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetApplications`: OperationResponseGridVOApplicationEntity
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetApplications`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetApplicationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | 
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | 
 **searchKey** | **string** | Fuzzy query parameters, support field application name | 
 **filtersFamilyId** | **int32** | Filter query parameters, support field familyId | 

### Return type

[**OperationResponseGridVOApplicationEntity**](OperationResponseGridVOApplicationEntity.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetApplicationsV2

> OperationResponseGridVOApplicationEntity GetApplicationsV2(ctx, omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).FiltersFamilyId(filtersFamilyId).Execute()

Get application list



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
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field application name (optional)
	filtersFamilyId := int32(56) // int32 | Filter query parameters, support field familyId (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetApplicationsV2(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).FiltersFamilyId(filtersFamilyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetApplicationsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetApplicationsV2`: OperationResponseGridVOApplicationEntity
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetApplicationsV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetApplicationsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **searchKey** | **string** | Fuzzy query parameters, support field application name | 
 **filtersFamilyId** | **int32** | Filter query parameters, support field familyId | 

### Return type

[**OperationResponseGridVOApplicationEntity**](OperationResponseGridVOApplicationEntity.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAssignRestrictions

> OperationResponseGridVORestrictionResultEntity GetAssignRestrictions(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get application control assigned restriction list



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
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1.
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetAssignRestrictions(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetAssignRestrictions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAssignRestrictions`: OperationResponseGridVORestrictionResultEntity
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetAssignRestrictions`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAssignRestrictionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | 
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | 

### Return type

[**OperationResponseGridVORestrictionResultEntity**](OperationResponseGridVORestrictionResultEntity.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAssignRestrictionsV2

> OperationResponseGridVORestrictionResultEntity GetAssignRestrictionsV2(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get application control assigned restriction list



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetAssignRestrictionsV2(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetAssignRestrictionsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAssignRestrictionsV2`: OperationResponseGridVORestrictionResultEntity
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetAssignRestrictionsV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAssignRestrictionsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVORestrictionResultEntity**](OperationResponseGridVORestrictionResultEntity.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetBlockApp

> OperationResponseApplicationGridVOApplicationStatTraffic GetBlockApp(ctx, omadacId, siteId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()

Get block app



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
	start := int64(789) // int64 | Start timestamp, in seconds, such as 1682000000
	end := int64(789) // int64 | End timestamp, in seconds, such as 1682000000
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1.
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetBlockApp(context.Background(), omadacId, siteId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetBlockApp``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetBlockApp`: OperationResponseApplicationGridVOApplicationStatTraffic
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetBlockApp`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetBlockAppRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **start** | **int64** | Start timestamp, in seconds, such as 1682000000 | 
 **end** | **int64** | End timestamp, in seconds, such as 1682000000 | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | 
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | 

### Return type

[**OperationResponseApplicationGridVOApplicationStatTraffic**](OperationResponseApplicationGridVOApplicationStatTraffic.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetBlockAppV2

> OperationResponseApplicationGridVOApplicationStatTraffic GetBlockAppV2(ctx, omadacId, siteId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()

Get block app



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
	start := int64(789) // int64 | Start timestamp, in seconds, such as 1682000000
	end := int64(789) // int64 | End timestamp, in seconds, such as 1682000000
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetBlockAppV2(context.Background(), omadacId, siteId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetBlockAppV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetBlockAppV2`: OperationResponseApplicationGridVOApplicationStatTraffic
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetBlockAppV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetBlockAppV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **start** | **int64** | Start timestamp, in seconds, such as 1682000000 | 
 **end** | **int64** | End timestamp, in seconds, such as 1682000000 | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseApplicationGridVOApplicationStatTraffic**](OperationResponseApplicationGridVOApplicationStatTraffic.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCategoryAppInfo

> OperationResponseListApplicationStatTraffic GetCategoryAppInfo(ctx, omadacId, siteId, familyId).Start(start).End(end).Execute()

Get app traffic in specific category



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
	start := int64(789) // int64 | Start timestamp, in seconds, such as 1682000000
	end := int64(789) // int64 | End timestamp, in seconds, such as 1682000000
	familyId := "familyId_example" // string | familyId

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetCategoryAppInfo(context.Background(), omadacId, siteId, familyId).Start(start).End(end).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetCategoryAppInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCategoryAppInfo`: OperationResponseListApplicationStatTraffic
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetCategoryAppInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**familyId** | **string** | familyId | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCategoryAppInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **start** | **int64** | Start timestamp, in seconds, such as 1682000000 | 
 **end** | **int64** | End timestamp, in seconds, such as 1682000000 | 


### Return type

[**OperationResponseListApplicationStatTraffic**](OperationResponseListApplicationStatTraffic.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCategoryAppInfoV2

> OperationResponseGridVOApplicationStatTraffic GetCategoryAppInfoV2(ctx, omadacId, siteId, familyId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()

Get app traffic in specific category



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
	familyId := "familyId_example" // string | Family ID
	start := int64(789) // int64 | Start timestamp, in seconds, such as 1682000000
	end := int64(789) // int64 | End timestamp, in seconds, such as 1682000000
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetCategoryAppInfoV2(context.Background(), omadacId, siteId, familyId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetCategoryAppInfoV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCategoryAppInfoV2`: OperationResponseGridVOApplicationStatTraffic
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetCategoryAppInfoV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**familyId** | **string** | Family ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCategoryAppInfoV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **start** | **int64** | Start timestamp, in seconds, such as 1682000000 | 
 **end** | **int64** | End timestamp, in seconds, such as 1682000000 | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOApplicationStatTraffic**](OperationResponseGridVOApplicationStatTraffic.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCategoryInfo

> OperationResponseApplicationGridVOCategoryTraffic GetCategoryInfo(ctx, omadacId, siteId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()

Get category info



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
	start := int64(789) // int64 | Start timestamp, in seconds, such as 1682000000
	end := int64(789) // int64 | End timestamp, in seconds, such as 1682000000
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1.
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetCategoryInfo(context.Background(), omadacId, siteId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetCategoryInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCategoryInfo`: OperationResponseApplicationGridVOCategoryTraffic
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetCategoryInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCategoryInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **start** | **int64** | Start timestamp, in seconds, such as 1682000000 | 
 **end** | **int64** | End timestamp, in seconds, such as 1682000000 | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | 
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | 

### Return type

[**OperationResponseApplicationGridVOCategoryTraffic**](OperationResponseApplicationGridVOCategoryTraffic.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCategoryInfoV2

> OperationResponseApplicationGridVOCategoryTraffic GetCategoryInfoV2(ctx, omadacId, siteId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()

Get category info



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
	start := int64(789) // int64 | Start timestamp, in seconds, such as 1682000000
	end := int64(789) // int64 | End timestamp, in seconds, such as 1682000000
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetCategoryInfoV2(context.Background(), omadacId, siteId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetCategoryInfoV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCategoryInfoV2`: OperationResponseApplicationGridVOCategoryTraffic
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetCategoryInfoV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCategoryInfoV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **start** | **int64** | Start timestamp, in seconds, such as 1682000000 | 
 **end** | **int64** | End timestamp, in seconds, such as 1682000000 | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseApplicationGridVOCategoryTraffic**](OperationResponseApplicationGridVOCategoryTraffic.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCategoryUserInfo

> OperationResponseListClientTrafficWithApplicationDetail GetCategoryUserInfo(ctx, omadacId, siteId, familyId).Start(start).End(end).Execute()

Get client traffic in specific category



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
	familyId := "familyId_example" // string | Family ID
	start := int64(789) // int64 | Start timestamp, in seconds, such as 1682000000
	end := int64(789) // int64 | End timestamp, in seconds, such as 1682000000

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetCategoryUserInfo(context.Background(), omadacId, siteId, familyId).Start(start).End(end).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetCategoryUserInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCategoryUserInfo`: OperationResponseListClientTrafficWithApplicationDetail
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetCategoryUserInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**familyId** | **string** | Family ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCategoryUserInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **start** | **int64** | Start timestamp, in seconds, such as 1682000000 | 
 **end** | **int64** | End timestamp, in seconds, such as 1682000000 | 

### Return type

[**OperationResponseListClientTrafficWithApplicationDetail**](OperationResponseListClientTrafficWithApplicationDetail.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCategoryUserInfoV2

> OperationResponseGridVOClientTrafficWithApplicationDetail GetCategoryUserInfoV2(ctx, omadacId, siteId, familyId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()

Get client traffic in specific category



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
	familyId := "familyId_example" // string | Family ID
	start := int64(789) // int64 | Start timestamp, in seconds, such as 1682000000
	end := int64(789) // int64 | End timestamp, in seconds, such as 1682000000
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetCategoryUserInfoV2(context.Background(), omadacId, siteId, familyId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetCategoryUserInfoV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCategoryUserInfoV2`: OperationResponseGridVOClientTrafficWithApplicationDetail
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetCategoryUserInfoV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**familyId** | **string** | Family ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCategoryUserInfoV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **start** | **int64** | Start timestamp, in seconds, such as 1682000000 | 
 **end** | **int64** | End timestamp, in seconds, such as 1682000000 | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOClientTrafficWithApplicationDetail**](OperationResponseGridVOClientTrafficWithApplicationDetail.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetClientTraffic

> OperationResponseClientTrafficGridVOClientTrafficWithApplicationDetail GetClientTraffic(ctx, omadacId, siteId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()

Get clients traffic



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
	start := int64(789) // int64 | Start timestamp, in seconds, such as 1682000000
	end := int64(789) // int64 | End timestamp, in seconds, such as 1682000000
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1.
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetClientTraffic(context.Background(), omadacId, siteId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetClientTraffic``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetClientTraffic`: OperationResponseClientTrafficGridVOClientTrafficWithApplicationDetail
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetClientTraffic`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetClientTrafficRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **start** | **int64** | Start timestamp, in seconds, such as 1682000000 | 
 **end** | **int64** | End timestamp, in seconds, such as 1682000000 | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | 
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | 

### Return type

[**OperationResponseClientTrafficGridVOClientTrafficWithApplicationDetail**](OperationResponseClientTrafficGridVOClientTrafficWithApplicationDetail.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetClientTrafficByGetV2

> OperationResponseClientTrafficGridVOClientTrafficWithApplicationDetail GetClientTrafficByGetV2(ctx, omadacId, siteId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()

Get clients traffic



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
	start := int64(789) // int64 | Start timestamp, in seconds, such as 1682000000
	end := int64(789) // int64 | End timestamp, in seconds, such as 1682000000
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetClientTrafficByGetV2(context.Background(), omadacId, siteId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetClientTrafficByGetV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetClientTrafficByGetV2`: OperationResponseClientTrafficGridVOClientTrafficWithApplicationDetail
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetClientTrafficByGetV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetClientTrafficByGetV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **start** | **int64** | Start timestamp, in seconds, such as 1682000000 | 
 **end** | **int64** | End timestamp, in seconds, such as 1682000000 | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseClientTrafficGridVOClientTrafficWithApplicationDetail**](OperationResponseClientTrafficGridVOClientTrafficWithApplicationDetail.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetClientTrafficByPostV2

> OperationResponseClientTrafficGridVOClientTrafficWithApplicationDetail GetClientTrafficByPostV2(ctx, omadacId, siteId).ClientTrafficV2QueryRequest(clientTrafficV2QueryRequest).Execute()

Query clients traffic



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
	clientTrafficV2QueryRequest := *openapiclient.NewClientTrafficV2QueryRequest() // ClientTrafficV2QueryRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetClientTrafficByPostV2(context.Background(), omadacId, siteId).ClientTrafficV2QueryRequest(clientTrafficV2QueryRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetClientTrafficByPostV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetClientTrafficByPostV2`: OperationResponseClientTrafficGridVOClientTrafficWithApplicationDetail
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetClientTrafficByPostV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetClientTrafficByPostV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **clientTrafficV2QueryRequest** | [**ClientTrafficV2QueryRequest**](ClientTrafficV2QueryRequest.md) |  | 

### Return type

[**OperationResponseClientTrafficGridVOClientTrafficWithApplicationDetail**](OperationResponseClientTrafficGridVOClientTrafficWithApplicationDetail.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetClientTrafficList

> OperationResponseClientTrafficGridVOClientUpDownTrafficDetailOpenApiVO GetClientTrafficList(ctx, omadacId, siteId).ClientTrafficOpenApiQueryDataV2VO(clientTrafficOpenApiQueryDataV2VO).Execute()

Get clients traffic list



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
	clientTrafficOpenApiQueryDataV2VO := *openapiclient.NewClientTrafficOpenApiQueryDataV2VO() // ClientTrafficOpenApiQueryDataV2VO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetClientTrafficList(context.Background(), omadacId, siteId).ClientTrafficOpenApiQueryDataV2VO(clientTrafficOpenApiQueryDataV2VO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetClientTrafficList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetClientTrafficList`: OperationResponseClientTrafficGridVOClientUpDownTrafficDetailOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetClientTrafficList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetClientTrafficListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **clientTrafficOpenApiQueryDataV2VO** | [**ClientTrafficOpenApiQueryDataV2VO**](ClientTrafficOpenApiQueryDataV2VO.md) |  | 

### Return type

[**OperationResponseClientTrafficGridVOClientUpDownTrafficDetailOpenApiVO**](OperationResponseClientTrafficGridVOClientUpDownTrafficDetailOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetClientTrafficListV2

> OperationResponseClientTrafficGridVOClientUpDownTrafficDetailOpenApiVO GetClientTrafficListV2(ctx, omadacId, siteId).ClientTrafficV2QueryRequest(clientTrafficV2QueryRequest).Execute()

Query clients traffic list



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
	clientTrafficV2QueryRequest := *openapiclient.NewClientTrafficV2QueryRequest() // ClientTrafficV2QueryRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetClientTrafficListV2(context.Background(), omadacId, siteId).ClientTrafficV2QueryRequest(clientTrafficV2QueryRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetClientTrafficListV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetClientTrafficListV2`: OperationResponseClientTrafficGridVOClientUpDownTrafficDetailOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetClientTrafficListV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetClientTrafficListV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **clientTrafficV2QueryRequest** | [**ClientTrafficV2QueryRequest**](ClientTrafficV2QueryRequest.md) |  | 

### Return type

[**OperationResponseClientTrafficGridVOClientUpDownTrafficDetailOpenApiVO**](OperationResponseClientTrafficGridVOClientUpDownTrafficDetailOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetClientTrafficV2

> OperationResponseClientTrafficGridVOClientTrafficWithApplicationDetail GetClientTrafficV2(ctx, omadacId, siteId).ClientTrafficOpenApiQueryDataVO(clientTrafficOpenApiQueryDataVO).Execute()

Get clients traffic V2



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
	clientTrafficOpenApiQueryDataVO := *openapiclient.NewClientTrafficOpenApiQueryDataVO() // ClientTrafficOpenApiQueryDataVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetClientTrafficV2(context.Background(), omadacId, siteId).ClientTrafficOpenApiQueryDataVO(clientTrafficOpenApiQueryDataVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetClientTrafficV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetClientTrafficV2`: OperationResponseClientTrafficGridVOClientTrafficWithApplicationDetail
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetClientTrafficV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetClientTrafficV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **clientTrafficOpenApiQueryDataVO** | [**ClientTrafficOpenApiQueryDataVO**](ClientTrafficOpenApiQueryDataVO.md) |  | 

### Return type

[**OperationResponseClientTrafficGridVOClientTrafficWithApplicationDetail**](OperationResponseClientTrafficGridVOClientTrafficWithApplicationDetail.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFamilies

> OperationResponseListFamilyEntity GetFamilies(ctx, omadacId, siteId).Execute()

Get family list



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
	resp, r, err := apiClient.ApplicationControlAPI.GetFamilies(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetFamilies``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFamilies`: OperationResponseListFamilyEntity
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetFamilies`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetFamiliesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseListFamilyEntity**](OperationResponseListFamilyEntity.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFamiliesV2

> OperationResponseListFamilyEntity GetFamiliesV2(ctx, omadacId, siteId).Execute()

Get family list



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
	resp, r, err := apiClient.ApplicationControlAPI.GetFamiliesV2(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetFamiliesV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFamiliesV2`: OperationResponseListFamilyEntity
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetFamiliesV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetFamiliesV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseListFamilyEntity**](OperationResponseListFamilyEntity.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFilters

> OperationResponseGridVOFilterEntity GetFilters(ctx, omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()

Get filter list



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
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1.
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20.
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field filter name (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetFilters(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetFilters``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFilters`: OperationResponseGridVOFilterEntity
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetFilters`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetFiltersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | 
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | 
 **searchKey** | **string** | Fuzzy query parameters, support field filter name | 

### Return type

[**OperationResponseGridVOFilterEntity**](OperationResponseGridVOFilterEntity.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFiltersV2

> OperationResponseGridVOFilterEntity GetFiltersV2(ctx, omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()

Get filter list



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
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field filter name (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetFiltersV2(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetFiltersV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFiltersV2`: OperationResponseGridVOFilterEntity
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetFiltersV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetFiltersV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **searchKey** | **string** | Fuzzy query parameters, support field filter name | 

### Return type

[**OperationResponseGridVOFilterEntity**](OperationResponseGridVOFilterEntity.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMostActiveApplications

> OperationResponseListApplicationTrafficWithClientCount GetMostActiveApplications(ctx, omadacId, siteId).Start(start).End(end).TopNum(topNum).Execute()

Get most active applications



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
	start := int64(789) // int64 | Start timestamp, in seconds, such as 1682000000
	end := int64(789) // int64 | End timestamp, in seconds, such as 1682000000
	topNum := int32(56) // int32 | Top number, such as 10. Defaults to 5. (optional) (default to 5)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetMostActiveApplications(context.Background(), omadacId, siteId).Start(start).End(end).TopNum(topNum).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetMostActiveApplications``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMostActiveApplications`: OperationResponseListApplicationTrafficWithClientCount
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetMostActiveApplications`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetMostActiveApplicationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **start** | **int64** | Start timestamp, in seconds, such as 1682000000 | 
 **end** | **int64** | End timestamp, in seconds, such as 1682000000 | 
 **topNum** | **int32** | Top number, such as 10. Defaults to 5. | [default to 5]

### Return type

[**OperationResponseListApplicationTrafficWithClientCount**](OperationResponseListApplicationTrafficWithClientCount.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMostActiveApplicationsV2

> OperationResponseListApplicationTrafficWithClientCount GetMostActiveApplicationsV2(ctx, omadacId, siteId).Start(start).End(end).TopNum(topNum).Execute()

Get most active applications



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
	start := int64(789) // int64 | Start timestamp, in seconds, such as 1682000000
	end := int64(789) // int64 | End timestamp, in seconds, such as 1682000000
	topNum := int32(56) // int32 | Top number, such as 10. Defaults to 5. (optional) (default to 5)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetMostActiveApplicationsV2(context.Background(), omadacId, siteId).Start(start).End(end).TopNum(topNum).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetMostActiveApplicationsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMostActiveApplicationsV2`: OperationResponseListApplicationTrafficWithClientCount
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetMostActiveApplicationsV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetMostActiveApplicationsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **start** | **int64** | Start timestamp, in seconds, such as 1682000000 | 
 **end** | **int64** | End timestamp, in seconds, such as 1682000000 | 
 **topNum** | **int32** | Top number, such as 10. Defaults to 5. | [default to 5]

### Return type

[**OperationResponseListApplicationTrafficWithClientCount**](OperationResponseListApplicationTrafficWithClientCount.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetRules

> OperationResponseGridVORuleResultEntity GetRules(ctx, omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()

Get rule list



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
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1.
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20.
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field rule name (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetRules(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetRules``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetRules`: OperationResponseGridVORuleResultEntity
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetRules`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetRulesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | 
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | 
 **searchKey** | **string** | Fuzzy query parameters, support field rule name | 

### Return type

[**OperationResponseGridVORuleResultEntity**](OperationResponseGridVORuleResultEntity.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetRulesV2

> OperationResponseGridVORuleResultEntity GetRulesV2(ctx, omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()

Get rule list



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
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field rule name (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetRulesV2(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetRulesV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetRulesV2`: OperationResponseGridVORuleResultEntity
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetRulesV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetRulesV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **searchKey** | **string** | Fuzzy query parameters, support field rule name | 

### Return type

[**OperationResponseGridVORuleResultEntity**](OperationResponseGridVORuleResultEntity.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSpecificAppInfo

> OperationResponseListClientTrafficWithApplicationDetail GetSpecificAppInfo(ctx, omadacId, siteId, applicationId).Start(start).End(end).Execute()

Get client traffic in specific app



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
	applicationId := "applicationId_example" // string | Application ID
	start := int64(789) // int64 | Start timestamp, in seconds, such as 1682000000
	end := int64(789) // int64 | End timestamp, in seconds, such as 1682000000

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetSpecificAppInfo(context.Background(), omadacId, siteId, applicationId).Start(start).End(end).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetSpecificAppInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSpecificAppInfo`: OperationResponseListClientTrafficWithApplicationDetail
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetSpecificAppInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**applicationId** | **string** | Application ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSpecificAppInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **start** | **int64** | Start timestamp, in seconds, such as 1682000000 | 
 **end** | **int64** | End timestamp, in seconds, such as 1682000000 | 

### Return type

[**OperationResponseListClientTrafficWithApplicationDetail**](OperationResponseListClientTrafficWithApplicationDetail.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSpecificAppInfoV2

> OperationResponseGridVOClientTrafficWithApplicationDetail GetSpecificAppInfoV2(ctx, omadacId, siteId, applicationId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()

Get client traffic in specific app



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
	applicationId := "applicationId_example" // string | Application ID
	start := int64(789) // int64 | Start timestamp, in seconds, such as 1682000000
	end := int64(789) // int64 | End timestamp, in seconds, such as 1682000000
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetSpecificAppInfoV2(context.Background(), omadacId, siteId, applicationId).Start(start).End(end).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetSpecificAppInfoV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSpecificAppInfoV2`: OperationResponseGridVOClientTrafficWithApplicationDetail
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetSpecificAppInfoV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**applicationId** | **string** | Application ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSpecificAppInfoV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **start** | **int64** | Start timestamp, in seconds, such as 1682000000 | 
 **end** | **int64** | End timestamp, in seconds, such as 1682000000 | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOClientTrafficWithApplicationDetail**](OperationResponseGridVOClientTrafficWithApplicationDetail.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSpecificClientInfo

> OperationResponseListApplicationStatTraffic GetSpecificClientInfo(ctx, omadacId, siteId, clientMac).Start(start).End(end).Execute()

Get app traffic in specific client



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
	clientMac := "clientMac_example" // string | Client Mac
	start := int64(789) // int64 | Start timestamp, in seconds, such as 1682000000
	end := int64(789) // int64 | End timestamp, in seconds, such as 1682000000

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetSpecificClientInfo(context.Background(), omadacId, siteId, clientMac).Start(start).End(end).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetSpecificClientInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSpecificClientInfo`: OperationResponseListApplicationStatTraffic
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetSpecificClientInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**clientMac** | **string** | Client Mac | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSpecificClientInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **start** | **int64** | Start timestamp, in seconds, such as 1682000000 | 
 **end** | **int64** | End timestamp, in seconds, such as 1682000000 | 

### Return type

[**OperationResponseListApplicationStatTraffic**](OperationResponseListApplicationStatTraffic.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSpecificClientInfoV2

> OperationResponseGridVOApplicationStatTraffic GetSpecificClientInfoV2(ctx, omadacId, siteId, clientMac).Start(start).End(end).Page(page).PageSize(pageSize).Execute()

Get app traffic in specific client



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
	clientMac := "clientMac_example" // string | Client MAC address, like AA-BB-CC-DD-EE-FF
	start := int64(789) // int64 | Start timestamp, in seconds, such as 1682000000
	end := int64(789) // int64 | End timestamp, in seconds, such as 1682000000
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationControlAPI.GetSpecificClientInfoV2(context.Background(), omadacId, siteId, clientMac).Start(start).End(end).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationControlAPI.GetSpecificClientInfoV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSpecificClientInfoV2`: OperationResponseGridVOApplicationStatTraffic
	fmt.Fprintf(os.Stdout, "Response from `ApplicationControlAPI.GetSpecificClientInfoV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**clientMac** | **string** | Client MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSpecificClientInfoV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **start** | **int64** | Start timestamp, in seconds, such as 1682000000 | 
 **end** | **int64** | End timestamp, in seconds, such as 1682000000 | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOApplicationStatTraffic**](OperationResponseGridVOApplicationStatTraffic.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

