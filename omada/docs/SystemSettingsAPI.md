# SystemSettingsAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CheckForHwcUpdateV2**](SystemSettingsAPI.md#checkforhwcupdatev2) | **Get** /openapi/v1/{omadacId}/system/setting/hardware/check-firmware | Check the Hardware Contoller update
[**CheckForUpdate**](SystemSettingsAPI.md#checkforupdate) | **Post** /openapi/v1/{omadacId}/system/setting/channel-update | Check for update
[**DeleteCertificate**](SystemSettingsAPI.md#deletecertificate) | **Delete** /openapi/v1/{omadacId}/system/setting/certificate/{cerId} | Delete an existing certificate
[**DeleteCertificateV2**](SystemSettingsAPI.md#deletecertificatev2) | **Delete** /openapi/v1/{omadacId}/system/setting/certificates/{cerId} | Delete an existing certificate
[**DeleteSSLKey**](SystemSettingsAPI.md#deletesslkey) | **Delete** /openapi/v1/{omadacId}/system/setting/ssl-key/{keyId} | Delete an existing SSL key
[**DisableControllerUpgradeNotification**](SystemSettingsAPI.md#disablecontrollerupgradenotification) | **Post** /openapi/v1/{omadacId}/notification/disable | Turn off the software update push switch
[**GetCertificate**](SystemSettingsAPI.md#getcertificate) | **Get** /openapi/v1/{omadacId}/system/setting/certificate | Get certificate
[**GetCertificateV2**](SystemSettingsAPI.md#getcertificatev2) | **Get** /openapi/v1/{omadacId}/files/system/setting/certificates | Get certificate
[**GetControllerPort**](SystemSettingsAPI.md#getcontrollerport) | **Get** /openapi/v1/{omadacId}/system/setting/controller-port | Get controller port
[**GetControllerStatus**](SystemSettingsAPI.md#getcontrollerstatus) | **Get** /openapi/v1/{omadacId}/system/setting/controller-status | Get controller status
[**GetDeviceAccessManagement**](SystemSettingsAPI.md#getdeviceaccessmanagement) | **Get** /openapi/v1/{omadacId}/controller/setting/services/device-access | Get device access management
[**GetHwcUpgradeStatus**](SystemSettingsAPI.md#gethwcupgradestatus) | **Get** /openapi/v1/{omadacId}/system/setting/hardware/upgradeStatus | Obtain the upgrade status of the Hardware Contoller
[**GetHwcUpgradeStatusV2**](SystemSettingsAPI.md#gethwcupgradestatusv2) | **Get** /openapi/v1/{omadacId}/system/setting/hardware/upgrade-status | Obtain the upgrade status of the Hardware Contoller
[**GetLogging**](SystemSettingsAPI.md#getlogging) | **Get** /openapi/v1/{omadacId}/system/setting/logging | Get logging
[**GetNotification**](SystemSettingsAPI.md#getnotification) | **Get** /openapi/v1/{omadacId}/controller/settings/network/notifications | Get device notification setting
[**GetPortalPort**](SystemSettingsAPI.md#getportalport) | **Get** /openapi/v1/{omadacId}/system/setting/portal-port | Get portal port
[**GetUpgradePort**](SystemSettingsAPI.md#getupgradeport) | **Get** /openapi/v1/{omadacId}/system/setting/upgrade-port | Get upgrade port
[**ModifyControllerPort**](SystemSettingsAPI.md#modifycontrollerport) | **Patch** /openapi/v1/{omadacId}/system/setting/controller-port | Modify controller port
[**ModifyDeviceAccessManagement**](SystemSettingsAPI.md#modifydeviceaccessmanagement) | **Patch** /openapi/v1/{omadacId}/controller/setting/services/device-access | Modify device access management
[**ModifyLogging**](SystemSettingsAPI.md#modifylogging) | **Patch** /openapi/v1/{omadacId}/system/setting/logging | Modify logging
[**ModifyNotification1**](SystemSettingsAPI.md#modifynotification1) | **Patch** /openapi/v1/{omadacId}/controller/settings/network/notifications | Modify device notification setting
[**ModifyPortalPort**](SystemSettingsAPI.md#modifyportalport) | **Patch** /openapi/v1/{omadacId}/system/setting/portal-port | Modify portal port
[**ModifyUpgradePort**](SystemSettingsAPI.md#modifyupgradeport) | **Patch** /openapi/v1/{omadacId}/system/setting/upgrade-port | Modify upgrade port
[**UpgradeHwc**](SystemSettingsAPI.md#upgradehwc) | **Post** /openapi/v1/{omadacId}/system/setting/hardware/upgradeFirmware | Upgrade the Hardware Contoller
[**UpgradeHwcV2**](SystemSettingsAPI.md#upgradehwcv2) | **Post** /openapi/v1/{omadacId}/system/setting/hardware/upgrade-firmware | Upgrade the Hardware Contoller
[**UploadCertificate**](SystemSettingsAPI.md#uploadcertificate) | **Post** /openapi/v1/{omadacId}/system/setting/certificate | Upload certificate
[**UploadCertificateV2**](SystemSettingsAPI.md#uploadcertificatev2) | **Post** /openapi/v1/{omadacId}/files/system/setting/certificates | Upload certificate
[**UploadSSLKey**](SystemSettingsAPI.md#uploadsslkey) | **Post** /openapi/v1/{omadacId}/system/setting/ssl-key | Upload SSL key



## CheckForHwcUpdateV2

> OperationResponseCheckHardWareUpgradeResponse CheckForHwcUpdateV2(ctx, omadacId).Execute()

Check the Hardware Contoller update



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
	resp, r, err := apiClient.SystemSettingsAPI.CheckForHwcUpdateV2(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.CheckForHwcUpdateV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CheckForHwcUpdateV2`: OperationResponseCheckHardWareUpgradeResponse
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.CheckForHwcUpdateV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCheckForHwcUpdateV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseCheckHardWareUpgradeResponse**](OperationResponseCheckHardWareUpgradeResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CheckForUpdate

> OperationResponseChannelUpgradeResponse CheckForUpdate(ctx, omadacId).ChannelUpgrade(channelUpgrade).Execute()

Check for update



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
	channelUpgrade := *openapiclient.NewChannelUpgrade() // ChannelUpgrade | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SystemSettingsAPI.CheckForUpdate(context.Background(), omadacId).ChannelUpgrade(channelUpgrade).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.CheckForUpdate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CheckForUpdate`: OperationResponseChannelUpgradeResponse
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.CheckForUpdate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCheckForUpdateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **channelUpgrade** | [**ChannelUpgrade**](ChannelUpgrade.md) |  | 

### Return type

[**OperationResponseChannelUpgradeResponse**](OperationResponseChannelUpgradeResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteCertificate

> OperationResponse DeleteCertificate(ctx, omadacId, cerId).Execute()

Delete an existing certificate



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
	cerId := "cerId_example" // string | Certificate ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SystemSettingsAPI.DeleteCertificate(context.Background(), omadacId, cerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.DeleteCertificate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteCertificate`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.DeleteCertificate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**cerId** | **string** | Certificate ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteCertificateRequest struct via the builder pattern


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


## DeleteCertificateV2

> OperationResponse DeleteCertificateV2(ctx, omadacId, cerId).Execute()

Delete an existing certificate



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
	cerId := "cerId_example" // string | Certificate ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SystemSettingsAPI.DeleteCertificateV2(context.Background(), omadacId, cerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.DeleteCertificateV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteCertificateV2`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.DeleteCertificateV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**cerId** | **string** | Certificate ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteCertificateV2Request struct via the builder pattern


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


## DeleteSSLKey

> OperationResponse DeleteSSLKey(ctx, omadacId, keyId).Execute()

Delete an existing SSL key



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
	keyId := "keyId_example" // string | SSL Key ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SystemSettingsAPI.DeleteSSLKey(context.Background(), omadacId, keyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.DeleteSSLKey``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteSSLKey`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.DeleteSSLKey`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**keyId** | **string** | SSL Key ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteSSLKeyRequest struct via the builder pattern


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


## DisableControllerUpgradeNotification

> OperationResponseWithoutResult DisableControllerUpgradeNotification(ctx, omadacId).Execute()

Turn off the software update push switch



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
	resp, r, err := apiClient.SystemSettingsAPI.DisableControllerUpgradeNotification(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.DisableControllerUpgradeNotification``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DisableControllerUpgradeNotification`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.DisableControllerUpgradeNotification`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDisableControllerUpgradeNotificationRequest struct via the builder pattern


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


## GetCertificate

> OperationResponseCertificate GetCertificate(ctx, omadacId).Execute()

Get certificate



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
	resp, r, err := apiClient.SystemSettingsAPI.GetCertificate(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.GetCertificate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCertificate`: OperationResponseCertificate
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.GetCertificate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCertificateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseCertificate**](OperationResponseCertificate.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCertificateV2

> OperationResponseCertificate GetCertificateV2(ctx, omadacId).Execute()

Get certificate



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
	resp, r, err := apiClient.SystemSettingsAPI.GetCertificateV2(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.GetCertificateV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCertificateV2`: OperationResponseCertificate
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.GetCertificateV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCertificateV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseCertificate**](OperationResponseCertificate.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetControllerPort

> OperationResponseControllerPort GetControllerPort(ctx, omadacId).Execute()

Get controller port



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
	resp, r, err := apiClient.SystemSettingsAPI.GetControllerPort(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.GetControllerPort``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetControllerPort`: OperationResponseControllerPort
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.GetControllerPort`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetControllerPortRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseControllerPort**](OperationResponseControllerPort.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetControllerStatus

> OperationResponseControllerStatus GetControllerStatus(ctx, omadacId).Execute()

Get controller status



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
	resp, r, err := apiClient.SystemSettingsAPI.GetControllerStatus(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.GetControllerStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetControllerStatus`: OperationResponseControllerStatus
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.GetControllerStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetControllerStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseControllerStatus**](OperationResponseControllerStatus.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDeviceAccessManagement

> OperationResponseDeviceAccessManagementVO GetDeviceAccessManagement(ctx, omadacId).Execute()

Get device access management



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
	resp, r, err := apiClient.SystemSettingsAPI.GetDeviceAccessManagement(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.GetDeviceAccessManagement``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDeviceAccessManagement`: OperationResponseDeviceAccessManagementVO
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.GetDeviceAccessManagement`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDeviceAccessManagementRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseDeviceAccessManagementVO**](OperationResponseDeviceAccessManagementVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetHwcUpgradeStatus

> OperationResponseHardWareUpgradeStatusResponse GetHwcUpgradeStatus(ctx, omadacId).Execute()

Obtain the upgrade status of the Hardware Contoller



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
	resp, r, err := apiClient.SystemSettingsAPI.GetHwcUpgradeStatus(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.GetHwcUpgradeStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetHwcUpgradeStatus`: OperationResponseHardWareUpgradeStatusResponse
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.GetHwcUpgradeStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetHwcUpgradeStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseHardWareUpgradeStatusResponse**](OperationResponseHardWareUpgradeStatusResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetHwcUpgradeStatusV2

> OperationResponseHardWareUpgradeStatusResponse GetHwcUpgradeStatusV2(ctx, omadacId).Execute()

Obtain the upgrade status of the Hardware Contoller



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
	resp, r, err := apiClient.SystemSettingsAPI.GetHwcUpgradeStatusV2(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.GetHwcUpgradeStatusV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetHwcUpgradeStatusV2`: OperationResponseHardWareUpgradeStatusResponse
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.GetHwcUpgradeStatusV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetHwcUpgradeStatusV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseHardWareUpgradeStatusResponse**](OperationResponseHardWareUpgradeStatusResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetLogging

> OperationResponseLogLevel GetLogging(ctx, omadacId).Execute()

Get logging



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
	resp, r, err := apiClient.SystemSettingsAPI.GetLogging(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.GetLogging``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetLogging`: OperationResponseLogLevel
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.GetLogging`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetLoggingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseLogLevel**](OperationResponseLogLevel.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetNotification

> OperationResponseNotificationVO GetNotification(ctx, omadacId).Execute()

Get device notification setting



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
	resp, r, err := apiClient.SystemSettingsAPI.GetNotification(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.GetNotification``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetNotification`: OperationResponseNotificationVO
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.GetNotification`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetNotificationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseNotificationVO**](OperationResponseNotificationVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetPortalPort

> OperationResponsePortalPort GetPortalPort(ctx, omadacId).Execute()

Get portal port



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
	resp, r, err := apiClient.SystemSettingsAPI.GetPortalPort(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.GetPortalPort``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPortalPort`: OperationResponsePortalPort
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.GetPortalPort`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetPortalPortRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponsePortalPort**](OperationResponsePortalPort.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetUpgradePort

> OperationResponseUpgradePort GetUpgradePort(ctx, omadacId).Execute()

Get upgrade port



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
	resp, r, err := apiClient.SystemSettingsAPI.GetUpgradePort(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.GetUpgradePort``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetUpgradePort`: OperationResponseUpgradePort
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.GetUpgradePort`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetUpgradePortRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseUpgradePort**](OperationResponseUpgradePort.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifyControllerPort

> OperationResponse ModifyControllerPort(ctx, omadacId).ControllerPort(controllerPort).Execute()

Modify controller port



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
	controllerPort := *openapiclient.NewControllerPort() // ControllerPort | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SystemSettingsAPI.ModifyControllerPort(context.Background(), omadacId).ControllerPort(controllerPort).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.ModifyControllerPort``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyControllerPort`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.ModifyControllerPort`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyControllerPortRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **controllerPort** | [**ControllerPort**](ControllerPort.md) |  | 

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


## ModifyDeviceAccessManagement

> OperationResponse ModifyDeviceAccessManagement(ctx, omadacId).DeviceAccessManagementVO(deviceAccessManagementVO).Execute()

Modify device access management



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
	deviceAccessManagementVO := *openapiclient.NewDeviceAccessManagementVO() // DeviceAccessManagementVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SystemSettingsAPI.ModifyDeviceAccessManagement(context.Background(), omadacId).DeviceAccessManagementVO(deviceAccessManagementVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.ModifyDeviceAccessManagement``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyDeviceAccessManagement`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.ModifyDeviceAccessManagement`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyDeviceAccessManagementRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **deviceAccessManagementVO** | [**DeviceAccessManagementVO**](DeviceAccessManagementVO.md) |  | 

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


## ModifyLogging

> OperationResponse ModifyLogging(ctx, omadacId).LogLevel(logLevel).Execute()

Modify logging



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
	logLevel := *openapiclient.NewLogLevel() // LogLevel | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SystemSettingsAPI.ModifyLogging(context.Background(), omadacId).LogLevel(logLevel).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.ModifyLogging``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyLogging`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.ModifyLogging`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyLoggingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **logLevel** | [**LogLevel**](LogLevel.md) |  | 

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


## ModifyNotification1

> OperationResponseWithoutResult ModifyNotification1(ctx, omadacId).NotificationVO(notificationVO).Execute()

Modify device notification setting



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
	notificationVO := *openapiclient.NewNotificationVO() // NotificationVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SystemSettingsAPI.ModifyNotification1(context.Background(), omadacId).NotificationVO(notificationVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.ModifyNotification1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyNotification1`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.ModifyNotification1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyNotification1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **notificationVO** | [**NotificationVO**](NotificationVO.md) |  | 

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


## ModifyPortalPort

> OperationResponse ModifyPortalPort(ctx, omadacId).PortalPort(portalPort).Execute()

Modify portal port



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
	portalPort := *openapiclient.NewPortalPort() // PortalPort | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SystemSettingsAPI.ModifyPortalPort(context.Background(), omadacId).PortalPort(portalPort).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.ModifyPortalPort``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyPortalPort`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.ModifyPortalPort`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyPortalPortRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **portalPort** | [**PortalPort**](PortalPort.md) |  | 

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


## ModifyUpgradePort

> OperationResponse ModifyUpgradePort(ctx, omadacId).UpgradePort(upgradePort).Execute()

Modify upgrade port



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
	upgradePort := *openapiclient.NewUpgradePort() // UpgradePort | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SystemSettingsAPI.ModifyUpgradePort(context.Background(), omadacId).UpgradePort(upgradePort).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.ModifyUpgradePort``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyUpgradePort`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.ModifyUpgradePort`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyUpgradePortRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **upgradePort** | [**UpgradePort**](UpgradePort.md) |  | 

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


## UpgradeHwc

> OperationResponse UpgradeHwc(ctx, omadacId).Execute()

Upgrade the Hardware Contoller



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
	resp, r, err := apiClient.SystemSettingsAPI.UpgradeHwc(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.UpgradeHwc``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpgradeHwc`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.UpgradeHwc`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpgradeHwcRequest struct via the builder pattern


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


## UpgradeHwcV2

> OperationResponse UpgradeHwcV2(ctx, omadacId).Execute()

Upgrade the Hardware Contoller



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
	resp, r, err := apiClient.SystemSettingsAPI.UpgradeHwcV2(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.UpgradeHwcV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpgradeHwcV2`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.UpgradeHwcV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpgradeHwcV2Request struct via the builder pattern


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


## UploadCertificate

> OperationResponse UploadCertificate(ctx, omadacId).CerName(cerName).File(file).Execute()

Upload certificate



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
	cerName := "cerName_example" // string | Upload certificate file name
	file := os.NewFile(1234, "some_file") // *os.File | Upload certificate file

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SystemSettingsAPI.UploadCertificate(context.Background(), omadacId).CerName(cerName).File(file).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.UploadCertificate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UploadCertificate`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.UploadCertificate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUploadCertificateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **cerName** | **string** | Upload certificate file name | 
 **file** | ***os.File** | Upload certificate file | 

### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UploadCertificateV2

> OperationResponse UploadCertificateV2(ctx, omadacId).CerName(cerName).File(file).Execute()

Upload certificate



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
	cerName := "cerName_example" // string | Upload certificate file name
	file := os.NewFile(1234, "some_file") // *os.File | Upload certificate file

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SystemSettingsAPI.UploadCertificateV2(context.Background(), omadacId).CerName(cerName).File(file).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.UploadCertificateV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UploadCertificateV2`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.UploadCertificateV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUploadCertificateV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **cerName** | **string** | Upload certificate file name | 
 **file** | ***os.File** | Upload certificate file | 

### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UploadSSLKey

> OperationResponse UploadSSLKey(ctx, omadacId).KeyName(keyName).File(file).Execute()

Upload SSL key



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
	keyName := "keyName_example" // string | The name used to identify the uploaded SSL key entry in the controller. Provide a non-empty name.
	file := os.NewFile(1234, "some_file") // *os.File | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SystemSettingsAPI.UploadSSLKey(context.Background(), omadacId).KeyName(keyName).File(file).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SystemSettingsAPI.UploadSSLKey``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UploadSSLKey`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `SystemSettingsAPI.UploadSSLKey`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUploadSSLKeyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **keyName** | **string** | The name used to identify the uploaded SSL key entry in the controller. Provide a non-empty name. | 
 **file** | ***os.File** |  | 

### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

