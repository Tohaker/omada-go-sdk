# DeviceAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AddDevices**](DeviceAPI.md#adddevices) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/multi-add | Batch add devices
[**AddDevicesByDeviceKey**](DeviceAPI.md#adddevicesbydevicekey) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/multi-devices/devicekey-add | Batch add devices by DEVICE KEY.
[**AddDevicesByDeviceKeyNew**](DeviceAPI.md#adddevicesbydevicekeynew) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/batch-add-by-device-key | Batch add devices by device key
[**AddDevicesBySn**](DeviceAPI.md#adddevicesbysn) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/multi-devices/sn-add | Batch add devices by SN
[**AddDevicesBySnWithMultiSite**](DeviceAPI.md#adddevicesbysnwithmultisite) | **Post** /openapi/v1/{omadacId}/multi-devices/sn-add | Batch add devices by SN with multi site
[**AddTag**](DeviceAPI.md#addtag) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/tag | Create new tag
[**AdoptDevice**](DeviceAPI.md#adoptdevice) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/start-adopt | Start adopt device
[**BatchAdopt**](DeviceAPI.md#batchadopt) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cmd/devices/batch-adopt | Batch adopt device
[**BatchDownloadDeviceInfo**](DeviceAPI.md#batchdownloaddeviceinfo) | **Post** /openapi/v1/{omadacId}/files/sites/{siteId}/cmd/devices/batch-downloadDeviceInfo | Batch download device information
[**BatchForgetDevice**](DeviceAPI.md#batchforgetdevice) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cmd/devices/batch-forget | Batch forget devices
[**BatchMoveSite**](DeviceAPI.md#batchmovesite) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cmd/devices/batch-move | Batch move devices to another site
[**BatchOnlineUpgrade**](DeviceAPI.md#batchonlineupgrade) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cmd/devices/batch-online-upgrade | Start batch online upgrade in device list
[**CancelRollingUpgrade**](DeviceAPI.md#cancelrollingupgrade) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/multi-devices/rolling-upgrade-tasks/{taskId} | End the rolling upgrade task
[**CheckMacType**](DeviceAPI.md#checkmactype) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/check-mac-type | Check the device type by MAC
[**CheckReplaceRecord**](DeviceAPI.md#checkreplacerecord) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/replace-device/check | Check replace record
[**CopyDeviceConfiguration**](DeviceAPI.md#copydeviceconfiguration) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/copy | Copy configuration
[**CreateReplaceRecord**](DeviceAPI.md#createreplacerecord) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/replace-device | Create replace record
[**CreateRetry**](DeviceAPI.md#createretry) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/retry | Retry add device
[**DeleteReplaceRecord**](DeviceAPI.md#deletereplacerecord) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/replace-device | Delete replace record
[**DeleteTag**](DeviceAPI.md#deletetag) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/devices/tag | Delete an existing tag
[**DeleteTagByPathVar**](DeviceAPI.md#deletetagbypathvar) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/devices/tag/{tagId} | Delete an existing tag
[**DownloadDeviceInfo**](DeviceAPI.md#downloaddeviceinfo) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/cmd/devices/{deviceMac}/downloadDeviceInfo/{type} | Download device information.
[**DownloadDeviceInfoNew**](DeviceAPI.md#downloaddeviceinfonew) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/cmd/devices/{deviceMac}/download-device-info/{type} | Download device information
[**ExistUnSupportRadSecDevice**](DeviceAPI.md#existunsupportradsecdevice) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/devices/un-support-radsec | Check for unsupported RadSec devices
[**ExportAddFailDevices**](DeviceAPI.md#exportaddfaildevices) | **Get** /openapi/v1/{omadacId}/devices/add/{operateId}/export | Export the device file that failed to add in GLOBAL view.
[**ExportGlobalDeviceList**](DeviceAPI.md#exportglobaldevicelist) | **Post** /openapi/v1/{omadacId}/devices/export | Export device list in global view
[**ExportPreConfigDevices**](DeviceAPI.md#exportpreconfigdevices) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/migrate/exportPreDevice | Export preconfigured devices of site.
[**ExportPreConfigDevicesGlobal**](DeviceAPI.md#exportpreconfigdevicesglobal) | **Post** /openapi/v1/{omadacId}/migrate/exportPreDevice | Export preconfigured devices in GLOBAL view.
[**ExportPreConfigDevicesGlobalNew**](DeviceAPI.md#exportpreconfigdevicesglobalnew) | **Post** /openapi/v1/{omadacId}/migrate/export-pre-device | Export preconfigured devices in global view
[**ExportPreConfigDevicesNew**](DeviceAPI.md#exportpreconfigdevicesnew) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/migrate/export-pre-device | Export preconfigured devices of site
[**ExportSiteDeviceList**](DeviceAPI.md#exportsitedevicelist) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/export | Export device list of site
[**ForceProvisionDevice**](DeviceAPI.md#forceprovisiondevice) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/force-provision | Force provision device
[**ForgetDevice**](DeviceAPI.md#forgetdevice) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/forget | Forget device
[**GetAddDevicesStatus**](DeviceAPI.md#getadddevicesstatus) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/multi-devices/add/{operateId}/status | Batch get added device status
[**GetAddDevicesStatusMultiSite**](DeviceAPI.md#getadddevicesstatusmultisite) | **Get** /openapi/v1/{omadacId}/multi-devices/add/{operateId}/status | Batch get added device status with multi site
[**GetAddDevicesStatusMultiSiteNew**](DeviceAPI.md#getadddevicesstatusmultisitenew) | **Get** /openapi/v1/{omadacId}/multi-devices/tasks/{operateId}/status | Batch get added device status with multi site
[**GetAddDevicesStatusNew**](DeviceAPI.md#getadddevicesstatusnew) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/multi-devices/tasks/{operateId}/status | Batch get added device status
[**GetAdoptAbleDevicesForGlobalBatchAdopt**](DeviceAPI.md#getadoptabledevicesforglobalbatchadopt) | **Get** /openapi/v1/{omadacId}/devices/batch/info | Batch get info of adoptable devices in global view
[**GetAdoptTip**](DeviceAPI.md#getadopttip) | **Get** /openapi/v1/{omadacId}/adopt-tip | Get adopt tip
[**GetAdoptedDeviceNumForFilter**](DeviceAPI.md#getadopteddevicenumforfilter) | **Get** /openapi/v1/{omadacId}/devices/filter/stat | Query the statistics of the filter list for global devices
[**GetAllDeviceBySite**](DeviceAPI.md#getalldevicebysite) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/devices/all | Get device list info
[**GetAutoSelectDevices**](DeviceAPI.md#getautoselectdevices) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/quick-action/network-wizard/auto-select-devices | Query auto select devices in quick-config page
[**GetBatchDeviceAdoptIds**](DeviceAPI.md#getbatchdeviceadoptids) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/cmd/devices/batch-adopt-id | Get batch adopt IDs
[**GetBatchDeviceAdoptResult**](DeviceAPI.md#getbatchdeviceadoptresult) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/cmd/devices/batch-adopt-result | Get batch adopt result
[**GetCheckFirmwareTaskResult**](DeviceAPI.md#getcheckfirmwaretaskresult) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/all-devices/check-latest-firmware-tasks/{taskId} | Get the result of the given check latest firmware task
[**GetDeviceAdoptResult**](DeviceAPI.md#getdeviceadoptresult) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/adopt-result | Get device adopt result
[**GetDeviceBatchConfigCapability**](DeviceAPI.md#getdevicebatchconfigcapability) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/batch-config | Get device batch config capability
[**GetDeviceIncidentCounts**](DeviceAPI.md#getdeviceincidentcounts) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/incidents | Query site device incident counts
[**GetDeviceList**](DeviceAPI.md#getdevicelist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/devices | Get site device list
[**GetDeviceRememberMe**](DeviceAPI.md#getdevicerememberme) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/remember | Get device remember config
[**GetDeviceWhiteList**](DeviceAPI.md#getdevicewhitelist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/device-white-list | Get the whitelist list of devices
[**GetDownloadDeviceInfoStatus**](DeviceAPI.md#getdownloaddeviceinfostatus) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/devices/batch-downloadDeviceInfo/{downloadId}/status | Get batch download device information status
[**GetExport**](DeviceAPI.md#getexport) | **Get** /openapi/v1/{omadacId}/devices/tasks/{operateId}/export | Export the device file that failed to add in global view
[**GetFirmwareInfo**](DeviceAPI.md#getfirmwareinfo) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/latest-firmware-info | Get the latest firmware info of the device
[**GetForgetProcess**](DeviceAPI.md#getforgetprocess) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/devices/forget/{forgetId}/status | Get batch forget process
[**GetGlobalDeviceAdoptionStat**](DeviceAPI.md#getglobaldeviceadoptionstat) | **Get** /openapi/v1/{omadacId}/devices/adoption/stat | Query global device adoption statistics
[**GetGlobalDeviceIncidentCounts**](DeviceAPI.md#getglobaldeviceincidentcounts) | **Post** /openapi/v1/{omadacId}/devices/incidents | Query global device incident counts
[**GetGlobalKnownDeviceList**](DeviceAPI.md#getglobalknowndevicelist) | **Get** /openapi/v1/{omadacId}/devices/known-devices | Get global known device list
[**GetGlobalUnknownDeviceList**](DeviceAPI.md#getglobalunknowndevicelist) | **Get** /openapi/v1/{omadacId}/devices/unknown-devices | Get global unknown device list
[**GetGridAdoptedBridgeDevicesBySite**](DeviceAPI.md#getgridadoptedbridgedevicesbysite) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/grid/bridge-devices/adopted | Get bridge group grouped devices
[**GetGridAdoptedDevicesStatByGlobal**](DeviceAPI.md#getgridadopteddevicesstatbyglobal) | **Get** /openapi/v1/{omadacId}/devices/stat | Query the statistics for the list of global adopted devices
[**GetGridPendingBridgeDevicesBySite**](DeviceAPI.md#getgridpendingbridgedevicesbysite) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/grid/bridge-devices/pending | Get bridge group ungrouped devices
[**GetGridPendingDevicesBySite**](DeviceAPI.md#getgridpendingdevicesbysite) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/grid/devices/pending | Get adoptable device list of target site
[**GetGridPendingDevicesBySiteWithVms**](DeviceAPI.md#getgridpendingdevicesbysitewithvms) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/grid/devices/pending-with-guard | Get adoptable device list of target site with VMS information
[**GetGridRebootScheduleDevicesBySite**](DeviceAPI.md#getgridrebootscheduledevicesbysite) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/grid/devices/reboot-schedule-devices | Get adopted devices list for rebootSchedule
[**GetManuallyUpgradeRes**](DeviceAPI.md#getmanuallyupgraderes) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/multi-devices/manually-upgrade-tasks/{taskId} | Get the result of the given manually upgrade task
[**GetMoveSiteProcess**](DeviceAPI.md#getmovesiteprocess) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/devices/move/{moveSiteId}/status | Get batch move site process
[**GetOnlineTimeline**](DeviceAPI.md#getonlinetimeline) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/timeline | Get device online timeline
[**GetOnlineUpgradeRes**](DeviceAPI.md#getonlineupgraderes) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/online-upgrade-result | Get online upgrade result
[**GetPendingDeviceForReplace**](DeviceAPI.md#getpendingdeviceforreplace) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/replace-device/list | Get adoptable device list for replace
[**GetReplaceRecord**](DeviceAPI.md#getreplacerecord) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/replace-device | Get replace record
[**GetRollingUpgradeRes**](DeviceAPI.md#getrollingupgraderes) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/multi-devices/rolling-upgrade-tasks/{taskId} | Get the result of the given rolling upgrade task
[**GetSingleForgetProcess**](DeviceAPI.md#getsingleforgetprocess) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/forget/{forgetId}/status | Get forget process of device
[**GetSingleMoveSiteProcess**](DeviceAPI.md#getsinglemovesiteprocess) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/move/{moveSiteId}/status | Get move site process of device
[**GetSiteDeviceStatForFilter**](DeviceAPI.md#getsitedevicestatforfilter) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/devices/filter/stat | Query the statistics of the filter list for site devices
[**GetTags**](DeviceAPI.md#gettags) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/devices/tag | Get tag list
[**GetUplinkDeviceInfo**](DeviceAPI.md#getuplinkdeviceinfo) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/uplink-info | Query uplink information for specified device MAC addresses under the site
[**LocateDevice**](DeviceAPI.md#locatedevice) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/locate | Locate device
[**LocatePorts**](DeviceAPI.md#locateports) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/locate/switch-ports | Locate multiple ports of multiple switches
[**ManuallyUpgrade**](DeviceAPI.md#manuallyupgrade) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/multi-devices/start-manually-upgrade | Start manually upgrade
[**ManuallyUpgradeNew**](DeviceAPI.md#manuallyupgradenew) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/batch-manually-upgrade | Start manually upgrade
[**ModifyDeviceRememberMe**](DeviceAPI.md#modifydevicerememberme) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/remember | Modify device remember config
[**ModifyReplaceRecord**](DeviceAPI.md#modifyreplacerecord) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/replace-device | Modify replace record
[**ModifyTag**](DeviceAPI.md#modifytag) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/devices/tag | Modify an existing tag
[**MoveSite**](DeviceAPI.md#movesite) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/site-move | Move site
[**MoveSiteForAps**](DeviceAPI.md#movesiteforaps) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/aps/site-move | Move APs to another site
[**OnlineCheckUpgrade**](DeviceAPI.md#onlinecheckupgrade) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/all-devices/start-check-latest-firmware | Start check latest firmware for all devices
[**OnlineCheckUpgradeNew**](DeviceAPI.md#onlinecheckupgradenew) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/check-firmware | Start check latest firmware for all devices
[**OnlineRollingUpgrade**](DeviceAPI.md#onlinerollingupgrade) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/multi-devices/start-rolling-upgrade | Start batch rolling upgrade
[**OnlineRollingUpgradeByQuery**](DeviceAPI.md#onlinerollingupgradebyquery) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cmd/devices/onlineRollingUpgrade | Start batch rolling upgrade By Query
[**OnlineRollingUpgradeByQueryNew**](DeviceAPI.md#onlinerollingupgradebyquerynew) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cmd/devices/online-rolling-upgrade | Start batch rolling upgrade by query
[**OnlineRollingUpgradeNew**](DeviceAPI.md#onlinerollingupgradenew) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/batch-rolling-upgrade | Start batch rolling upgrade
[**OnlineUpgrade**](DeviceAPI.md#onlineupgrade) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/start-online-upgrade | Start online upgrade
[**RebootDevice**](DeviceAPI.md#rebootdevice) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/reboot | Reboot device
[**RetryAddDevice**](DeviceAPI.md#retryadddevice) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/add/retry | Retry add device
[**SearchGlobalDevice**](DeviceAPI.md#searchglobaldevice) | **Get** /openapi/v1/{omadacId}/devices | Global search for devices returns the devices under the sites that have permissions
[**UpdateDeviceTag**](DeviceAPI.md#updatedevicetag) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/multi-devices/tag | Set device tag for given devices
[**UpdateDeviceTagNew**](DeviceAPI.md#updatedevicetagnew) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/batch-set-tag | Set device tag for given devices
[**UploadUpgradeFile**](DeviceAPI.md#uploadupgradefile) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/devices/upgrade-file | Upload device firmware
[**UploadUpgradeFileNew**](DeviceAPI.md#uploadupgradefilenew) | **Post** /openapi/v1/{omadacId}/files/sites/{siteId}/devices/upgrade-file | Upload device firmware



## AddDevices

> OperationResponseDeviceAddRespOpenApiVO AddDevices(ctx, omadacId, siteId).DeviceListAddOpenApiVO(deviceListAddOpenApiVO).Execute()

Batch add devices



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
	deviceListAddOpenApiVO := *openapiclient.NewDeviceListAddOpenApiVO([]openapiclient.AddDeviceVO{*openapiclient.NewAddDeviceVO()}) // DeviceListAddOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.AddDevices(context.Background(), omadacId, siteId).DeviceListAddOpenApiVO(deviceListAddOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.AddDevices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddDevices`: OperationResponseDeviceAddRespOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.AddDevices`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddDevicesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **deviceListAddOpenApiVO** | [**DeviceListAddOpenApiVO**](DeviceListAddOpenApiVO.md) |  | 

### Return type

[**OperationResponseDeviceAddRespOpenApiVO**](OperationResponseDeviceAddRespOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AddDevicesByDeviceKey

> OperationResponseDeviceAddRespOpenApiVO AddDevicesByDeviceKey(ctx, omadacId, siteId).DeviceListAddByDevicekeyOpenApiVO(deviceListAddByDevicekeyOpenApiVO).Execute()

Batch add devices by DEVICE KEY.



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
	deviceListAddByDevicekeyOpenApiVO := *openapiclient.NewDeviceListAddByDevicekeyOpenApiVO([]openapiclient.AddDeviceByDevicekeyOpenApiVO{*openapiclient.NewAddDeviceByDevicekeyOpenApiVO()}) // DeviceListAddByDevicekeyOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.AddDevicesByDeviceKey(context.Background(), omadacId, siteId).DeviceListAddByDevicekeyOpenApiVO(deviceListAddByDevicekeyOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.AddDevicesByDeviceKey``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddDevicesByDeviceKey`: OperationResponseDeviceAddRespOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.AddDevicesByDeviceKey`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddDevicesByDeviceKeyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **deviceListAddByDevicekeyOpenApiVO** | [**DeviceListAddByDevicekeyOpenApiVO**](DeviceListAddByDevicekeyOpenApiVO.md) |  | 

### Return type

[**OperationResponseDeviceAddRespOpenApiVO**](OperationResponseDeviceAddRespOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AddDevicesByDeviceKeyNew

> OperationResponseDeviceAddRespOpenApiVO AddDevicesByDeviceKeyNew(ctx, omadacId, siteId).DeviceListAddByDevicekeyOpenApiVO(deviceListAddByDevicekeyOpenApiVO).Execute()

Batch add devices by device key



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
	deviceListAddByDevicekeyOpenApiVO := *openapiclient.NewDeviceListAddByDevicekeyOpenApiVO([]openapiclient.AddDeviceByDevicekeyOpenApiVO{*openapiclient.NewAddDeviceByDevicekeyOpenApiVO()}) // DeviceListAddByDevicekeyOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.AddDevicesByDeviceKeyNew(context.Background(), omadacId, siteId).DeviceListAddByDevicekeyOpenApiVO(deviceListAddByDevicekeyOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.AddDevicesByDeviceKeyNew``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddDevicesByDeviceKeyNew`: OperationResponseDeviceAddRespOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.AddDevicesByDeviceKeyNew`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddDevicesByDeviceKeyNewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **deviceListAddByDevicekeyOpenApiVO** | [**DeviceListAddByDevicekeyOpenApiVO**](DeviceListAddByDevicekeyOpenApiVO.md) |  | 

### Return type

[**OperationResponseDeviceAddRespOpenApiVO**](OperationResponseDeviceAddRespOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AddDevicesBySn

> OperationResponseDeviceAddRespOpenApiVO AddDevicesBySn(ctx, omadacId, siteId).DeviceListAddBySnOpenApiVO(deviceListAddBySnOpenApiVO).Execute()

Batch add devices by SN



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
	deviceListAddBySnOpenApiVO := *openapiclient.NewDeviceListAddBySnOpenApiVO([]openapiclient.AddDeviceBySnOpenApiVO{*openapiclient.NewAddDeviceBySnOpenApiVO()}) // DeviceListAddBySnOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.AddDevicesBySn(context.Background(), omadacId, siteId).DeviceListAddBySnOpenApiVO(deviceListAddBySnOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.AddDevicesBySn``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddDevicesBySn`: OperationResponseDeviceAddRespOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.AddDevicesBySn`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddDevicesBySnRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **deviceListAddBySnOpenApiVO** | [**DeviceListAddBySnOpenApiVO**](DeviceListAddBySnOpenApiVO.md) |  | 

### Return type

[**OperationResponseDeviceAddRespOpenApiVO**](OperationResponseDeviceAddRespOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AddDevicesBySnWithMultiSite

> OperationResponseDeviceAddRespOpenApiVO AddDevicesBySnWithMultiSite(ctx, omadacId).DeviceListAddMultiSiteBySnOpenApiVO(deviceListAddMultiSiteBySnOpenApiVO).Execute()

Batch add devices by SN with multi site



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
	deviceListAddMultiSiteBySnOpenApiVO := *openapiclient.NewDeviceListAddMultiSiteBySnOpenApiVO([]openapiclient.AddDeviceWithSiteBySnOpenApiVO{*openapiclient.NewAddDeviceWithSiteBySnOpenApiVO()}) // DeviceListAddMultiSiteBySnOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.AddDevicesBySnWithMultiSite(context.Background(), omadacId).DeviceListAddMultiSiteBySnOpenApiVO(deviceListAddMultiSiteBySnOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.AddDevicesBySnWithMultiSite``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddDevicesBySnWithMultiSite`: OperationResponseDeviceAddRespOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.AddDevicesBySnWithMultiSite`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddDevicesBySnWithMultiSiteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **deviceListAddMultiSiteBySnOpenApiVO** | [**DeviceListAddMultiSiteBySnOpenApiVO**](DeviceListAddMultiSiteBySnOpenApiVO.md) |  | 

### Return type

[**OperationResponseDeviceAddRespOpenApiVO**](OperationResponseDeviceAddRespOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AddTag

> OperationResponseTagRespOpenApiVO AddTag(ctx, omadacId, siteId).TagOpenApiVO(tagOpenApiVO).Execute()

Create new tag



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
	tagOpenApiVO := *openapiclient.NewTagOpenApiVO("Name_example") // TagOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.AddTag(context.Background(), omadacId, siteId).TagOpenApiVO(tagOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.AddTag``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddTag`: OperationResponseTagRespOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.AddTag`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddTagRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **tagOpenApiVO** | [**TagOpenApiVO**](TagOpenApiVO.md) |  | 

### Return type

[**OperationResponseTagRespOpenApiVO**](OperationResponseTagRespOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AdoptDevice

> OperationResponseWithoutResult AdoptDevice(ctx, omadacId, siteId, deviceMac).AdoptDeviceRequest(adoptDeviceRequest).Execute()

Start adopt device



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	adoptDeviceRequest := *openapiclient.NewAdoptDeviceRequest() // AdoptDeviceRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.AdoptDevice(context.Background(), omadacId, siteId, deviceMac).AdoptDeviceRequest(adoptDeviceRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.AdoptDevice``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AdoptDevice`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.AdoptDevice`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiAdoptDeviceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **adoptDeviceRequest** | [**AdoptDeviceRequest**](AdoptDeviceRequest.md) |  | 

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


## BatchAdopt

> OperationResponseWithoutResult BatchAdopt(ctx, omadacId, siteId).BatchAdoptDeviceRequest(batchAdoptDeviceRequest).Execute()

Batch adopt device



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
	batchAdoptDeviceRequest := *openapiclient.NewBatchAdoptDeviceRequest() // BatchAdoptDeviceRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.BatchAdopt(context.Background(), omadacId, siteId).BatchAdoptDeviceRequest(batchAdoptDeviceRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.BatchAdopt``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchAdopt`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.BatchAdopt`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchAdoptRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **batchAdoptDeviceRequest** | [**BatchAdoptDeviceRequest**](BatchAdoptDeviceRequest.md) |  | 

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


## BatchDownloadDeviceInfo

> OperationResponseWithoutResult BatchDownloadDeviceInfo(ctx, omadacId, siteId).BatchDownloadDeviceInfoRequest(batchDownloadDeviceInfoRequest).Execute()

Batch download device information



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
	batchDownloadDeviceInfoRequest := *openapiclient.NewBatchDownloadDeviceInfoRequest() // BatchDownloadDeviceInfoRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.BatchDownloadDeviceInfo(context.Background(), omadacId, siteId).BatchDownloadDeviceInfoRequest(batchDownloadDeviceInfoRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.BatchDownloadDeviceInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchDownloadDeviceInfo`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.BatchDownloadDeviceInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchDownloadDeviceInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **batchDownloadDeviceInfoRequest** | [**BatchDownloadDeviceInfoRequest**](BatchDownloadDeviceInfoRequest.md) |  | 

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


## BatchForgetDevice

> OperationResponseForgetResultVO BatchForgetDevice(ctx, omadacId, siteId).BatchForgetDeviceRequest(batchForgetDeviceRequest).Execute()

Batch forget devices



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
	batchForgetDeviceRequest := *openapiclient.NewBatchForgetDeviceRequest() // BatchForgetDeviceRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.BatchForgetDevice(context.Background(), omadacId, siteId).BatchForgetDeviceRequest(batchForgetDeviceRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.BatchForgetDevice``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchForgetDevice`: OperationResponseForgetResultVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.BatchForgetDevice`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchForgetDeviceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **batchForgetDeviceRequest** | [**BatchForgetDeviceRequest**](BatchForgetDeviceRequest.md) |  | 

### Return type

[**OperationResponseForgetResultVO**](OperationResponseForgetResultVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## BatchMoveSite

> OperationResponseMoveSiteIdOpenApiVO BatchMoveSite(ctx, omadacId, siteId).BatchMoveToSiteRequest(batchMoveToSiteRequest).Execute()

Batch move devices to another site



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
	batchMoveToSiteRequest := *openapiclient.NewBatchMoveToSiteRequest("TargetSite_example") // BatchMoveToSiteRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.BatchMoveSite(context.Background(), omadacId, siteId).BatchMoveToSiteRequest(batchMoveToSiteRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.BatchMoveSite``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchMoveSite`: OperationResponseMoveSiteIdOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.BatchMoveSite`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchMoveSiteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **batchMoveToSiteRequest** | [**BatchMoveToSiteRequest**](BatchMoveToSiteRequest.md) |  | 

### Return type

[**OperationResponseMoveSiteIdOpenApiVO**](OperationResponseMoveSiteIdOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## BatchOnlineUpgrade

> OperationResponseUpgradeResultOpenApiVO BatchOnlineUpgrade(ctx, omadacId, siteId).BatchUpgradeRequest(batchUpgradeRequest).Execute()

Start batch online upgrade in device list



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
	batchUpgradeRequest := *openapiclient.NewBatchUpgradeRequest() // BatchUpgradeRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.BatchOnlineUpgrade(context.Background(), omadacId, siteId).BatchUpgradeRequest(batchUpgradeRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.BatchOnlineUpgrade``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchOnlineUpgrade`: OperationResponseUpgradeResultOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.BatchOnlineUpgrade`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchOnlineUpgradeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **batchUpgradeRequest** | [**BatchUpgradeRequest**](BatchUpgradeRequest.md) |  | 

### Return type

[**OperationResponseUpgradeResultOpenApiVO**](OperationResponseUpgradeResultOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CancelRollingUpgrade

> OperationResponseWithoutResult CancelRollingUpgrade(ctx, omadacId, siteId, taskId).Execute()

End the rolling upgrade task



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
	taskId := "taskId_example" // string | Task ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.CancelRollingUpgrade(context.Background(), omadacId, siteId, taskId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.CancelRollingUpgrade``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CancelRollingUpgrade`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.CancelRollingUpgrade`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**taskId** | **string** | Task ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCancelRollingUpgradeRequest struct via the builder pattern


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


## CheckMacType

> OperationResponseCheckMacTypeOpenApiVO CheckMacType(ctx, omadacId, siteId, deviceMac).Execute()

Check the device type by MAC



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.CheckMacType(context.Background(), omadacId, siteId, deviceMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.CheckMacType``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CheckMacType`: OperationResponseCheckMacTypeOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.CheckMacType`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiCheckMacTypeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseCheckMacTypeOpenApiVO**](OperationResponseCheckMacTypeOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CheckReplaceRecord

> OperationResponseReplaceConfigRespVO CheckReplaceRecord(ctx, omadacId, siteId, deviceMac).CheckReplaceVO(checkReplaceVO).Execute()

Check replace record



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	checkReplaceVO := *openapiclient.NewCheckReplaceVO("DeviceKey_example") // CheckReplaceVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.CheckReplaceRecord(context.Background(), omadacId, siteId, deviceMac).CheckReplaceVO(checkReplaceVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.CheckReplaceRecord``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CheckReplaceRecord`: OperationResponseReplaceConfigRespVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.CheckReplaceRecord`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiCheckReplaceRecordRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **checkReplaceVO** | [**CheckReplaceVO**](CheckReplaceVO.md) |  | 

### Return type

[**OperationResponseReplaceConfigRespVO**](OperationResponseReplaceConfigRespVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CopyDeviceConfiguration

> OperationResponseWithoutResult CopyDeviceConfiguration(ctx, omadacId, siteId).DeviceCopyConfigurationOpenApiVO(deviceCopyConfigurationOpenApiVO).Execute()

Copy configuration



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
	deviceCopyConfigurationOpenApiVO := *openapiclient.NewDeviceCopyConfigurationOpenApiVO("SourceMac_example", "TargetMac_example") // DeviceCopyConfigurationOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.CopyDeviceConfiguration(context.Background(), omadacId, siteId).DeviceCopyConfigurationOpenApiVO(deviceCopyConfigurationOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.CopyDeviceConfiguration``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CopyDeviceConfiguration`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.CopyDeviceConfiguration`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCopyDeviceConfigurationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **deviceCopyConfigurationOpenApiVO** | [**DeviceCopyConfigurationOpenApiVO**](DeviceCopyConfigurationOpenApiVO.md) |  | 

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


## CreateReplaceRecord

> OperationResponseWithoutResult CreateReplaceRecord(ctx, omadacId, siteId, deviceMac).DeviceReplaceSettingVO(deviceReplaceSettingVO).Execute()

Create replace record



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	deviceReplaceSettingVO := *openapiclient.NewDeviceReplaceSettingVO() // DeviceReplaceSettingVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.CreateReplaceRecord(context.Background(), omadacId, siteId, deviceMac).DeviceReplaceSettingVO(deviceReplaceSettingVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.CreateReplaceRecord``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateReplaceRecord`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.CreateReplaceRecord`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateReplaceRecordRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **deviceReplaceSettingVO** | [**DeviceReplaceSettingVO**](DeviceReplaceSettingVO.md) |  | 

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


## CreateRetry

> OperationResponseRetryAddDeviceRespOpenApiVO CreateRetry(ctx, omadacId, siteId, deviceMac).RetryAddDeviceOpenApiVO(retryAddDeviceOpenApiVO).Execute()

Retry add device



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	retryAddDeviceOpenApiVO := *openapiclient.NewRetryAddDeviceOpenApiVO() // RetryAddDeviceOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.CreateRetry(context.Background(), omadacId, siteId, deviceMac).RetryAddDeviceOpenApiVO(retryAddDeviceOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.CreateRetry``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateRetry`: OperationResponseRetryAddDeviceRespOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.CreateRetry`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateRetryRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **retryAddDeviceOpenApiVO** | [**RetryAddDeviceOpenApiVO**](RetryAddDeviceOpenApiVO.md) |  | 

### Return type

[**OperationResponseRetryAddDeviceRespOpenApiVO**](OperationResponseRetryAddDeviceRespOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteReplaceRecord

> OperationResponseWithoutResult DeleteReplaceRecord(ctx, omadacId, siteId, deviceMac).Execute()

Delete replace record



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.DeleteReplaceRecord(context.Background(), omadacId, siteId, deviceMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.DeleteReplaceRecord``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteReplaceRecord`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.DeleteReplaceRecord`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteReplaceRecordRequest struct via the builder pattern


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


## DeleteTag

> OperationResponseWithoutResult DeleteTag(ctx, omadacId, siteId).DeleteTagOpenApiVO(deleteTagOpenApiVO).Execute()

Delete an existing tag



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
	deleteTagOpenApiVO := *openapiclient.NewDeleteTagOpenApiVO("TagId_example") // DeleteTagOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.DeleteTag(context.Background(), omadacId, siteId).DeleteTagOpenApiVO(deleteTagOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.DeleteTag``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteTag`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.DeleteTag`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteTagRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **deleteTagOpenApiVO** | [**DeleteTagOpenApiVO**](DeleteTagOpenApiVO.md) |  | 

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


## DeleteTagByPathVar

> OperationResponseWithoutResult DeleteTagByPathVar(ctx, omadacId, siteId, tagId).Execute()

Delete an existing tag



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
	tagId := "tagId_example" // string | Tag ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.DeleteTagByPathVar(context.Background(), omadacId, siteId, tagId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.DeleteTagByPathVar``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteTagByPathVar`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.DeleteTagByPathVar`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**tagId** | **string** | Tag ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteTagByPathVarRequest struct via the builder pattern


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


## DownloadDeviceInfo

> OperationResponse DownloadDeviceInfo(ctx, omadacId, siteId, deviceMac, type_).Execute()

Download device information.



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	type_ := "type__example" // string | Device Type. Supported type: ap, gateway, switch, olt.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.DownloadDeviceInfo(context.Background(), omadacId, siteId, deviceMac, type_).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.DownloadDeviceInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DownloadDeviceInfo`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.DownloadDeviceInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 
**type_** | **string** | Device Type. Supported type: ap, gateway, switch, olt. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDownloadDeviceInfoRequest struct via the builder pattern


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


## DownloadDeviceInfoNew

> OperationResponse DownloadDeviceInfoNew(ctx, omadacId, siteId, deviceMac, type_).Execute()

Download device information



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	type_ := "type__example" // string | Device Type. Supported type: ap, gateway, switch, olt.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.DownloadDeviceInfoNew(context.Background(), omadacId, siteId, deviceMac, type_).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.DownloadDeviceInfoNew``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DownloadDeviceInfoNew`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.DownloadDeviceInfoNew`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 
**type_** | **string** | Device Type. Supported type: ap, gateway, switch, olt. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDownloadDeviceInfoNewRequest struct via the builder pattern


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


## ExistUnSupportRadSecDevice

> OperationResponseUnSupportRadSecOpenApiVO ExistUnSupportRadSecDevice(ctx, omadacId, siteId).Execute()

Check for unsupported RadSec devices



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
	resp, r, err := apiClient.DeviceAPI.ExistUnSupportRadSecDevice(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.ExistUnSupportRadSecDevice``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExistUnSupportRadSecDevice`: OperationResponseUnSupportRadSecOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.ExistUnSupportRadSecDevice`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExistUnSupportRadSecDeviceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseUnSupportRadSecOpenApiVO**](OperationResponseUnSupportRadSecOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ExportAddFailDevices

> OperationResponse ExportAddFailDevices(ctx, omadacId, operateId).Format(format).Execute()

Export the device file that failed to add in GLOBAL view.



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
	operateId := "operateId_example" // string | Add device operation ID
	format := int32(56) // int32 | File format. 0: CSV, 1: XLSX

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.ExportAddFailDevices(context.Background(), omadacId, operateId).Format(format).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.ExportAddFailDevices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportAddFailDevices`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.ExportAddFailDevices`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**operateId** | **string** | Add device operation ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExportAddFailDevicesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **format** | **int32** | File format. 0: CSV, 1: XLSX | 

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


## ExportGlobalDeviceList

> OperationResponse ExportGlobalDeviceList(ctx, omadacId).ExportGlobalDeviceListOpenApiVO(exportGlobalDeviceListOpenApiVO).Execute()

Export device list in global view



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
	exportGlobalDeviceListOpenApiVO := *openapiclient.NewExportGlobalDeviceListOpenApiVO(int32(123), int32(123)) // ExportGlobalDeviceListOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.ExportGlobalDeviceList(context.Background(), omadacId).ExportGlobalDeviceListOpenApiVO(exportGlobalDeviceListOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.ExportGlobalDeviceList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportGlobalDeviceList`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.ExportGlobalDeviceList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExportGlobalDeviceListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **exportGlobalDeviceListOpenApiVO** | [**ExportGlobalDeviceListOpenApiVO**](ExportGlobalDeviceListOpenApiVO.md) |  | 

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


## ExportPreConfigDevices

> OperationResponse ExportPreConfigDevices(ctx, omadacId, siteId).Execute()

Export preconfigured devices of site.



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
	resp, r, err := apiClient.DeviceAPI.ExportPreConfigDevices(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.ExportPreConfigDevices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportPreConfigDevices`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.ExportPreConfigDevices`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExportPreConfigDevicesRequest struct via the builder pattern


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


## ExportPreConfigDevicesGlobal

> OperationResponse ExportPreConfigDevicesGlobal(ctx, omadacId).Execute()

Export preconfigured devices in GLOBAL view.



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
	resp, r, err := apiClient.DeviceAPI.ExportPreConfigDevicesGlobal(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.ExportPreConfigDevicesGlobal``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportPreConfigDevicesGlobal`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.ExportPreConfigDevicesGlobal`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExportPreConfigDevicesGlobalRequest struct via the builder pattern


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


## ExportPreConfigDevicesGlobalNew

> OperationResponse ExportPreConfigDevicesGlobalNew(ctx, omadacId).Execute()

Export preconfigured devices in global view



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
	resp, r, err := apiClient.DeviceAPI.ExportPreConfigDevicesGlobalNew(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.ExportPreConfigDevicesGlobalNew``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportPreConfigDevicesGlobalNew`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.ExportPreConfigDevicesGlobalNew`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExportPreConfigDevicesGlobalNewRequest struct via the builder pattern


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


## ExportPreConfigDevicesNew

> OperationResponse ExportPreConfigDevicesNew(ctx, omadacId, siteId).Execute()

Export preconfigured devices of site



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
	resp, r, err := apiClient.DeviceAPI.ExportPreConfigDevicesNew(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.ExportPreConfigDevicesNew``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportPreConfigDevicesNew`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.ExportPreConfigDevicesNew`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExportPreConfigDevicesNewRequest struct via the builder pattern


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


## ExportSiteDeviceList

> OperationResponse ExportSiteDeviceList(ctx, omadacId, siteId).ExportGlobalDeviceListOpenApiVO(exportGlobalDeviceListOpenApiVO).Execute()

Export device list of site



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
	exportGlobalDeviceListOpenApiVO := *openapiclient.NewExportGlobalDeviceListOpenApiVO(int32(123), int32(123)) // ExportGlobalDeviceListOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.ExportSiteDeviceList(context.Background(), omadacId, siteId).ExportGlobalDeviceListOpenApiVO(exportGlobalDeviceListOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.ExportSiteDeviceList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportSiteDeviceList`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.ExportSiteDeviceList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExportSiteDeviceListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **exportGlobalDeviceListOpenApiVO** | [**ExportGlobalDeviceListOpenApiVO**](ExportGlobalDeviceListOpenApiVO.md) |  | 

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


## ForceProvisionDevice

> OperationResponseWithoutResult ForceProvisionDevice(ctx, omadacId, siteId, deviceMac).Execute()

Force provision device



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.ForceProvisionDevice(context.Background(), omadacId, siteId, deviceMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.ForceProvisionDevice``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ForceProvisionDevice`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.ForceProvisionDevice`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiForceProvisionDeviceRequest struct via the builder pattern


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


## ForgetDevice

> OperationResponseWithoutResult ForgetDevice(ctx, omadacId, siteId, deviceMac).ForgetDeviceOpenApiVO(forgetDeviceOpenApiVO).Execute()

Forget device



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	forgetDeviceOpenApiVO := *openapiclient.NewForgetDeviceOpenApiVO() // ForgetDeviceOpenApiVO |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.ForgetDevice(context.Background(), omadacId, siteId, deviceMac).ForgetDeviceOpenApiVO(forgetDeviceOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.ForgetDevice``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ForgetDevice`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.ForgetDevice`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiForgetDeviceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **forgetDeviceOpenApiVO** | [**ForgetDeviceOpenApiVO**](ForgetDeviceOpenApiVO.md) |  | 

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


## GetAddDevicesStatus

> OperationResponseDeviceAddProcessRespVO GetAddDevicesStatus(ctx, omadacId, siteId, operateId).Execute()

Batch get added device status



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
	operateId := "operateId_example" // string | Add device operation ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetAddDevicesStatus(context.Background(), omadacId, siteId, operateId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetAddDevicesStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAddDevicesStatus`: OperationResponseDeviceAddProcessRespVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetAddDevicesStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**operateId** | **string** | Add device operation ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAddDevicesStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseDeviceAddProcessRespVO**](OperationResponseDeviceAddProcessRespVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAddDevicesStatusMultiSite

> OperationResponseDeviceAddProcessRespVO GetAddDevicesStatusMultiSite(ctx, omadacId, operateId).Execute()

Batch get added device status with multi site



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
	operateId := "operateId_example" // string | Add device operation ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetAddDevicesStatusMultiSite(context.Background(), omadacId, operateId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetAddDevicesStatusMultiSite``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAddDevicesStatusMultiSite`: OperationResponseDeviceAddProcessRespVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetAddDevicesStatusMultiSite`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**operateId** | **string** | Add device operation ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAddDevicesStatusMultiSiteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseDeviceAddProcessRespVO**](OperationResponseDeviceAddProcessRespVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAddDevicesStatusMultiSiteNew

> OperationResponseDeviceAddProcessRespVO GetAddDevicesStatusMultiSiteNew(ctx, omadacId, operateId).Execute()

Batch get added device status with multi site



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
	operateId := "operateId_example" // string | Add device operation ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetAddDevicesStatusMultiSiteNew(context.Background(), omadacId, operateId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetAddDevicesStatusMultiSiteNew``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAddDevicesStatusMultiSiteNew`: OperationResponseDeviceAddProcessRespVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetAddDevicesStatusMultiSiteNew`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**operateId** | **string** | Add device operation ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAddDevicesStatusMultiSiteNewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseDeviceAddProcessRespVO**](OperationResponseDeviceAddProcessRespVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAddDevicesStatusNew

> OperationResponseDeviceAddProcessRespVO GetAddDevicesStatusNew(ctx, omadacId, siteId, operateId).Execute()

Batch get added device status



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
	operateId := "operateId_example" // string | Add device operation ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetAddDevicesStatusNew(context.Background(), omadacId, siteId, operateId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetAddDevicesStatusNew``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAddDevicesStatusNew`: OperationResponseDeviceAddProcessRespVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetAddDevicesStatusNew`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**operateId** | **string** | Add device operation ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAddDevicesStatusNewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseDeviceAddProcessRespVO**](OperationResponseDeviceAddProcessRespVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAdoptAbleDevicesForGlobalBatchAdopt

> OperationResponseGridVOBriefDeviceInfoDetailForBatchAdoptOpenApiVO GetAdoptAbleDevicesForGlobalBatchAdopt(ctx, omadacId).Page(page).PageSize(pageSize).SortsName(sortsName).SortsStatus(sortsStatus).SortsIp(sortsIp).SearchKey(searchKey).FiltersTag(filtersTag).Execute()

Batch get info of adoptable devices in global view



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
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)
	sortsName := "sortsName_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	sortsStatus := "sortsStatus_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	sortsIp := "sortsIp_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field name,mac,ip (optional)
	filtersTag := "filtersTag_example" // string | Filter query parameters, support field tag name (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetAdoptAbleDevicesForGlobalBatchAdopt(context.Background(), omadacId).Page(page).PageSize(pageSize).SortsName(sortsName).SortsStatus(sortsStatus).SortsIp(sortsIp).SearchKey(searchKey).FiltersTag(filtersTag).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetAdoptAbleDevicesForGlobalBatchAdopt``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAdoptAbleDevicesForGlobalBatchAdopt`: OperationResponseGridVOBriefDeviceInfoDetailForBatchAdoptOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetAdoptAbleDevicesForGlobalBatchAdopt`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAdoptAbleDevicesForGlobalBatchAdoptRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **sortsName** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **sortsStatus** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **sortsIp** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **searchKey** | **string** | Fuzzy query parameters, support field name,mac,ip | 
 **filtersTag** | **string** | Filter query parameters, support field tag name | 

### Return type

[**OperationResponseGridVOBriefDeviceInfoDetailForBatchAdoptOpenApiVO**](OperationResponseGridVOBriefDeviceInfoDetailForBatchAdoptOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAdoptTip

> OperationResponseAdoptTipOpenApiVO GetAdoptTip(ctx, omadacId).Execute()

Get adopt tip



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
	resp, r, err := apiClient.DeviceAPI.GetAdoptTip(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetAdoptTip``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAdoptTip`: OperationResponseAdoptTipOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetAdoptTip`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAdoptTipRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseAdoptTipOpenApiVO**](OperationResponseAdoptTipOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAdoptedDeviceNumForFilter

> OperationResponseListDeviceColumnsFilterStatVO GetAdoptedDeviceNumForFilter(ctx, omadacId).Execute()

Query the statistics of the filter list for global devices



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
	resp, r, err := apiClient.DeviceAPI.GetAdoptedDeviceNumForFilter(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetAdoptedDeviceNumForFilter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAdoptedDeviceNumForFilter`: OperationResponseListDeviceColumnsFilterStatVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetAdoptedDeviceNumForFilter`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAdoptedDeviceNumForFilterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseListDeviceColumnsFilterStatVO**](OperationResponseListDeviceColumnsFilterStatVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAllDeviceBySite

> OperationResponseListDeviceInfo GetAllDeviceBySite(ctx, omadacId, siteId).Execute()

Get device list info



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
	resp, r, err := apiClient.DeviceAPI.GetAllDeviceBySite(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetAllDeviceBySite``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAllDeviceBySite`: OperationResponseListDeviceInfo
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetAllDeviceBySite`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAllDeviceBySiteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseListDeviceInfo**](OperationResponseListDeviceInfo.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAutoSelectDevices

> OperationResponseQueryDeviceListOpenApiVO GetAutoSelectDevices(ctx, omadacId, siteId).QueryDeviceListOpenApiVO(queryDeviceListOpenApiVO).Execute()

Query auto select devices in quick-config page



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
	queryDeviceListOpenApiVO := *openapiclient.NewQueryDeviceListOpenApiVO([]string{"Macs_example"}) // QueryDeviceListOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetAutoSelectDevices(context.Background(), omadacId, siteId).QueryDeviceListOpenApiVO(queryDeviceListOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetAutoSelectDevices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAutoSelectDevices`: OperationResponseQueryDeviceListOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetAutoSelectDevices`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAutoSelectDevicesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **queryDeviceListOpenApiVO** | [**QueryDeviceListOpenApiVO**](QueryDeviceListOpenApiVO.md) |  | 

### Return type

[**OperationResponseQueryDeviceListOpenApiVO**](OperationResponseQueryDeviceListOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetBatchDeviceAdoptIds

> OperationResponseBatchAdoptIdResult GetBatchDeviceAdoptIds(ctx, omadacId, siteId).Execute()

Get batch adopt IDs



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
	resp, r, err := apiClient.DeviceAPI.GetBatchDeviceAdoptIds(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetBatchDeviceAdoptIds``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetBatchDeviceAdoptIds`: OperationResponseBatchAdoptIdResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetBatchDeviceAdoptIds`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetBatchDeviceAdoptIdsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseBatchAdoptIdResult**](OperationResponseBatchAdoptIdResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetBatchDeviceAdoptResult

> OperationResponseBatchAdoptGridVOBatchAdoptResult GetBatchDeviceAdoptResult(ctx, omadacId, siteId).BatchAdoptId(batchAdoptId).AdoptStatus(adoptStatus).Page(page).PageSize(pageSize).Execute()

Get batch adopt result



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
	batchAdoptId := "batchAdoptId_example" // string | Batch adopt id.
	adoptStatus := int32(56) // int32 | Adopt status. 0: success; 1: adopting; -1: fail; 2:all
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetBatchDeviceAdoptResult(context.Background(), omadacId, siteId).BatchAdoptId(batchAdoptId).AdoptStatus(adoptStatus).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetBatchDeviceAdoptResult``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetBatchDeviceAdoptResult`: OperationResponseBatchAdoptGridVOBatchAdoptResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetBatchDeviceAdoptResult`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetBatchDeviceAdoptResultRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **batchAdoptId** | **string** | Batch adopt id. | 
 **adoptStatus** | **int32** | Adopt status. 0: success; 1: adopting; -1: fail; 2:all | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseBatchAdoptGridVOBatchAdoptResult**](OperationResponseBatchAdoptGridVOBatchAdoptResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCheckFirmwareTaskResult

> OperationResponseCheckFirmwareRes GetCheckFirmwareTaskResult(ctx, omadacId, siteId, taskId).Execute()

Get the result of the given check latest firmware task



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
	taskId := "taskId_example" // string | Task ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetCheckFirmwareTaskResult(context.Background(), omadacId, siteId, taskId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetCheckFirmwareTaskResult``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCheckFirmwareTaskResult`: OperationResponseCheckFirmwareRes
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetCheckFirmwareTaskResult`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**taskId** | **string** | Task ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCheckFirmwareTaskResultRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseCheckFirmwareRes**](OperationResponseCheckFirmwareRes.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDeviceAdoptResult

> OperationResponseAdoptResult GetDeviceAdoptResult(ctx, omadacId, siteId, deviceMac).Execute()

Get device adopt result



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetDeviceAdoptResult(context.Background(), omadacId, siteId, deviceMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetDeviceAdoptResult``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDeviceAdoptResult`: OperationResponseAdoptResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetDeviceAdoptResult`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDeviceAdoptResultRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseAdoptResult**](OperationResponseAdoptResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDeviceBatchConfigCapability

> OperationResponseDeviceBatchConfigCapability GetDeviceBatchConfigCapability(ctx, omadacId, siteId).QueryDeviceListOpenApiVO(queryDeviceListOpenApiVO).Execute()

Get device batch config capability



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
	queryDeviceListOpenApiVO := *openapiclient.NewQueryDeviceListOpenApiVO([]string{"Macs_example"}) // QueryDeviceListOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetDeviceBatchConfigCapability(context.Background(), omadacId, siteId).QueryDeviceListOpenApiVO(queryDeviceListOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetDeviceBatchConfigCapability``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDeviceBatchConfigCapability`: OperationResponseDeviceBatchConfigCapability
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetDeviceBatchConfigCapability`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDeviceBatchConfigCapabilityRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **queryDeviceListOpenApiVO** | [**QueryDeviceListOpenApiVO**](QueryDeviceListOpenApiVO.md) |  | 

### Return type

[**OperationResponseDeviceBatchConfigCapability**](OperationResponseDeviceBatchConfigCapability.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDeviceIncidentCounts

> OperationResponseDeviceIncidentCountResultOpenApiVO GetDeviceIncidentCounts(ctx, omadacId, siteId).DeviceIncidentCountRequestOpenApiVO(deviceIncidentCountRequestOpenApiVO).Execute()

Query site device incident counts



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
	deviceIncidentCountRequestOpenApiVO := *openapiclient.NewDeviceIncidentCountRequestOpenApiVO() // DeviceIncidentCountRequestOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetDeviceIncidentCounts(context.Background(), omadacId, siteId).DeviceIncidentCountRequestOpenApiVO(deviceIncidentCountRequestOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetDeviceIncidentCounts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDeviceIncidentCounts`: OperationResponseDeviceIncidentCountResultOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetDeviceIncidentCounts`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDeviceIncidentCountsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **deviceIncidentCountRequestOpenApiVO** | [**DeviceIncidentCountRequestOpenApiVO**](DeviceIncidentCountRequestOpenApiVO.md) |  | 

### Return type

[**OperationResponseDeviceIncidentCountResultOpenApiVO**](OperationResponseDeviceIncidentCountResultOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDeviceList

> OperationResponseGridVODeviceInfo GetDeviceList(ctx, omadacId, siteId).Page(page).PageSize(pageSize).SortsName(sortsName).SortsStatus(sortsStatus).SortsIp(sortsIp).SearchKey(searchKey).FiltersTag(filtersTag).Execute()

Get site device list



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
	sortsName := "sortsName_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	sortsStatus := "sortsStatus_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	sortsIp := "sortsIp_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field name,mac,ip (optional)
	filtersTag := "filtersTag_example" // string | Filter query parameters, support field tag name (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetDeviceList(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).SortsName(sortsName).SortsStatus(sortsStatus).SortsIp(sortsIp).SearchKey(searchKey).FiltersTag(filtersTag).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetDeviceList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDeviceList`: OperationResponseGridVODeviceInfo
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetDeviceList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDeviceListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **sortsName** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **sortsStatus** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **sortsIp** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **searchKey** | **string** | Fuzzy query parameters, support field name,mac,ip | 
 **filtersTag** | **string** | Filter query parameters, support field tag name | 

### Return type

[**OperationResponseGridVODeviceInfo**](OperationResponseGridVODeviceInfo.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDeviceRememberMe

> OperationResponseDeviceRememberConfig GetDeviceRememberMe(ctx, omadacId, siteId, deviceMac).Execute()

Get device remember config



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetDeviceRememberMe(context.Background(), omadacId, siteId, deviceMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetDeviceRememberMe``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDeviceRememberMe`: OperationResponseDeviceRememberConfig
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetDeviceRememberMe`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDeviceRememberMeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseDeviceRememberConfig**](OperationResponseDeviceRememberConfig.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDeviceWhiteList

> OperationResponseListWhiteDeviceInfoOpenApiVO GetDeviceWhiteList(ctx, omadacId, siteId).Execute()

Get the whitelist list of devices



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
	resp, r, err := apiClient.DeviceAPI.GetDeviceWhiteList(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetDeviceWhiteList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDeviceWhiteList`: OperationResponseListWhiteDeviceInfoOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetDeviceWhiteList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDeviceWhiteListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseListWhiteDeviceInfoOpenApiVO**](OperationResponseListWhiteDeviceInfoOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDownloadDeviceInfoStatus

> OperationResponseWithoutResult GetDownloadDeviceInfoStatus(ctx, omadacId, siteId, downloadId).Execute()

Get batch download device information status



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
	downloadId := "downloadId_example" // string | Download ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetDownloadDeviceInfoStatus(context.Background(), omadacId, siteId, downloadId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetDownloadDeviceInfoStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDownloadDeviceInfoStatus`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetDownloadDeviceInfoStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**downloadId** | **string** | Download ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDownloadDeviceInfoStatusRequest struct via the builder pattern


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


## GetExport

> OperationResponse GetExport(ctx, omadacId, operateId).Format(format).Execute()

Export the device file that failed to add in global view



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
	operateId := "operateId_example" // string | Add device operation ID
	format := int32(56) // int32 | File format. 0: CSV, 1: XLSX

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetExport(context.Background(), omadacId, operateId).Format(format).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetExport``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetExport`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetExport`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**operateId** | **string** | Add device operation ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetExportRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **format** | **int32** | File format. 0: CSV, 1: XLSX | 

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


## GetFirmwareInfo

> OperationResponseDeviceFirmwareInfo GetFirmwareInfo(ctx, omadacId, siteId, deviceMac).Execute()

Get the latest firmware info of the device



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetFirmwareInfo(context.Background(), omadacId, siteId, deviceMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetFirmwareInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFirmwareInfo`: OperationResponseDeviceFirmwareInfo
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetFirmwareInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetFirmwareInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseDeviceFirmwareInfo**](OperationResponseDeviceFirmwareInfo.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetForgetProcess

> OperationResponseWithoutResult GetForgetProcess(ctx, omadacId, siteId, forgetId).Execute()

Get batch forget process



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
	forgetId := "forgetId_example" // string | Forget ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetForgetProcess(context.Background(), omadacId, siteId, forgetId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetForgetProcess``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetForgetProcess`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetForgetProcess`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**forgetId** | **string** | Forget ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetForgetProcessRequest struct via the builder pattern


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


## GetGlobalDeviceAdoptionStat

> OperationResponseGlobalDeviceAdoptionStatOpenApiVO GetGlobalDeviceAdoptionStat(ctx, omadacId).Execute()

Query global device adoption statistics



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
	resp, r, err := apiClient.DeviceAPI.GetGlobalDeviceAdoptionStat(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetGlobalDeviceAdoptionStat``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGlobalDeviceAdoptionStat`: OperationResponseGlobalDeviceAdoptionStatOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetGlobalDeviceAdoptionStat`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGlobalDeviceAdoptionStatRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseGlobalDeviceAdoptionStatOpenApiVO**](OperationResponseGlobalDeviceAdoptionStatOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGlobalDeviceIncidentCounts

> OperationResponseDeviceIncidentCountResultOpenApiVO GetGlobalDeviceIncidentCounts(ctx, omadacId).DeviceIncidentCountRequestOpenApiVO(deviceIncidentCountRequestOpenApiVO).Execute()

Query global device incident counts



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
	deviceIncidentCountRequestOpenApiVO := *openapiclient.NewDeviceIncidentCountRequestOpenApiVO() // DeviceIncidentCountRequestOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetGlobalDeviceIncidentCounts(context.Background(), omadacId).DeviceIncidentCountRequestOpenApiVO(deviceIncidentCountRequestOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetGlobalDeviceIncidentCounts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGlobalDeviceIncidentCounts`: OperationResponseDeviceIncidentCountResultOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetGlobalDeviceIncidentCounts`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGlobalDeviceIncidentCountsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **deviceIncidentCountRequestOpenApiVO** | [**DeviceIncidentCountRequestOpenApiVO**](DeviceIncidentCountRequestOpenApiVO.md) |  | 

### Return type

[**OperationResponseDeviceIncidentCountResultOpenApiVO**](OperationResponseDeviceIncidentCountResultOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGlobalKnownDeviceList

> OperationResponseGridVOGlobalKnownDeviceOpenApiVO GetGlobalKnownDeviceList(ctx, omadacId).Page(page).PageSize(pageSize).SortsMac(sortsMac).SearchMacs(searchMacs).SearchNames(searchNames).SearchModels(searchModels).SearchSns(searchSns).FiltersTag(filtersTag).FiltersDeviceSeriesType(filtersDeviceSeriesType).Execute()

Get global known device list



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
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)
	sortsMac := "sortsMac_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	searchMacs := "searchMacs_example" // string | Fuzzy query parameters, support field mac (optional)
	searchNames := "searchNames_example" // string | Fuzzy query parameters, support field name (optional)
	searchModels := "searchModels_example" // string | Fuzzy query parameters, support field model (optional)
	searchSns := "searchSns_example" // string | Fuzzy query parameters, support field sn (optional)
	filtersTag := "filtersTag_example" // string | Filter query parameters, support field tag ID (optional)
	filtersDeviceSeriesType := "filtersDeviceSeriesType_example" // string | Filter query parameters, support field Device series type. 0: basic; 1: pro. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetGlobalKnownDeviceList(context.Background(), omadacId).Page(page).PageSize(pageSize).SortsMac(sortsMac).SearchMacs(searchMacs).SearchNames(searchNames).SearchModels(searchModels).SearchSns(searchSns).FiltersTag(filtersTag).FiltersDeviceSeriesType(filtersDeviceSeriesType).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetGlobalKnownDeviceList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGlobalKnownDeviceList`: OperationResponseGridVOGlobalKnownDeviceOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetGlobalKnownDeviceList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGlobalKnownDeviceListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **sortsMac** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **searchMacs** | **string** | Fuzzy query parameters, support field mac | 
 **searchNames** | **string** | Fuzzy query parameters, support field name | 
 **searchModels** | **string** | Fuzzy query parameters, support field model | 
 **searchSns** | **string** | Fuzzy query parameters, support field sn | 
 **filtersTag** | **string** | Filter query parameters, support field tag ID | 
 **filtersDeviceSeriesType** | **string** | Filter query parameters, support field Device series type. 0: basic; 1: pro. | 

### Return type

[**OperationResponseGridVOGlobalKnownDeviceOpenApiVO**](OperationResponseGridVOGlobalKnownDeviceOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGlobalUnknownDeviceList

> OperationResponseGridVOGlobalUnknownDeviceOpenApiVO GetGlobalUnknownDeviceList(ctx, omadacId).Page(page).PageSize(pageSize).SortsMac(sortsMac).SearchMacs(searchMacs).SearchNames(searchNames).SearchModels(searchModels).Execute()

Get global unknown device list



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
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)
	sortsMac := "sortsMac_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	searchMacs := "searchMacs_example" // string | Fuzzy query parameters, support field mac (optional)
	searchNames := "searchNames_example" // string | Fuzzy query parameters, support field name (optional)
	searchModels := "searchModels_example" // string | Fuzzy query parameters, support field model (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetGlobalUnknownDeviceList(context.Background(), omadacId).Page(page).PageSize(pageSize).SortsMac(sortsMac).SearchMacs(searchMacs).SearchNames(searchNames).SearchModels(searchModels).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetGlobalUnknownDeviceList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGlobalUnknownDeviceList`: OperationResponseGridVOGlobalUnknownDeviceOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetGlobalUnknownDeviceList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGlobalUnknownDeviceListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **sortsMac** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **searchMacs** | **string** | Fuzzy query parameters, support field mac | 
 **searchNames** | **string** | Fuzzy query parameters, support field name | 
 **searchModels** | **string** | Fuzzy query parameters, support field model | 

### Return type

[**OperationResponseGridVOGlobalUnknownDeviceOpenApiVO**](OperationResponseGridVOGlobalUnknownDeviceOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridAdoptedBridgeDevicesBySite

> OperationResponseAdoptedBridgeDeviceGridDeviceInfo GetGridAdoptedBridgeDevicesBySite(ctx, omadacId, siteId).Page(page).PageSize(pageSize).SortsMac(sortsMac).SearchMacs(searchMacs).SearchNames(searchNames).SearchModels(searchModels).SearchSns(searchSns).FiltersTag(filtersTag).FiltersDeviceSeriesType(filtersDeviceSeriesType).Execute()

Get bridge group grouped devices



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
	sortsMac := "sortsMac_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	searchMacs := "searchMacs_example" // string | Fuzzy query parameters, support field mac (optional)
	searchNames := "searchNames_example" // string | Fuzzy query parameters, support field name (optional)
	searchModels := "searchModels_example" // string | Fuzzy query parameters, support field model (optional)
	searchSns := "searchSns_example" // string | Fuzzy query parameters, support field sn (optional)
	filtersTag := "filtersTag_example" // string | Filter query parameters, support field tag ID (optional)
	filtersDeviceSeriesType := "filtersDeviceSeriesType_example" // string | Filter query parameters, support field Device series type. 0: basic; 1: pro. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetGridAdoptedBridgeDevicesBySite(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).SortsMac(sortsMac).SearchMacs(searchMacs).SearchNames(searchNames).SearchModels(searchModels).SearchSns(searchSns).FiltersTag(filtersTag).FiltersDeviceSeriesType(filtersDeviceSeriesType).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetGridAdoptedBridgeDevicesBySite``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridAdoptedBridgeDevicesBySite`: OperationResponseAdoptedBridgeDeviceGridDeviceInfo
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetGridAdoptedBridgeDevicesBySite`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridAdoptedBridgeDevicesBySiteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **sortsMac** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **searchMacs** | **string** | Fuzzy query parameters, support field mac | 
 **searchNames** | **string** | Fuzzy query parameters, support field name | 
 **searchModels** | **string** | Fuzzy query parameters, support field model | 
 **searchSns** | **string** | Fuzzy query parameters, support field sn | 
 **filtersTag** | **string** | Filter query parameters, support field tag ID | 
 **filtersDeviceSeriesType** | **string** | Filter query parameters, support field Device series type. 0: basic; 1: pro. | 

### Return type

[**OperationResponseAdoptedBridgeDeviceGridDeviceInfo**](OperationResponseAdoptedBridgeDeviceGridDeviceInfo.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridAdoptedDevicesStatByGlobal

> OperationResponseGlobalDeviceStatOpenApiVO GetGridAdoptedDevicesStatByGlobal(ctx, omadacId).SortsName(sortsName).SortsStatus(sortsStatus).SortsIp(sortsIp).SearchKey(searchKey).FiltersTag(filtersTag).Execute()

Query the statistics for the list of global adopted devices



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
	sortsName := "sortsName_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	sortsStatus := "sortsStatus_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	sortsIp := "sortsIp_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field name,mac,ip (optional)
	filtersTag := "filtersTag_example" // string | Filter query parameters, support field tag name (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetGridAdoptedDevicesStatByGlobal(context.Background(), omadacId).SortsName(sortsName).SortsStatus(sortsStatus).SortsIp(sortsIp).SearchKey(searchKey).FiltersTag(filtersTag).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetGridAdoptedDevicesStatByGlobal``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridAdoptedDevicesStatByGlobal`: OperationResponseGlobalDeviceStatOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetGridAdoptedDevicesStatByGlobal`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridAdoptedDevicesStatByGlobalRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **sortsName** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **sortsStatus** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **sortsIp** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **searchKey** | **string** | Fuzzy query parameters, support field name,mac,ip | 
 **filtersTag** | **string** | Filter query parameters, support field tag name | 

### Return type

[**OperationResponseGlobalDeviceStatOpenApiVO**](OperationResponseGlobalDeviceStatOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridPendingBridgeDevicesBySite

> OperationResponseGridVODeviceInfo GetGridPendingBridgeDevicesBySite(ctx, omadacId, siteId).Page(page).PageSize(pageSize).SortsMac(sortsMac).SearchMacs(searchMacs).SearchNames(searchNames).SearchModels(searchModels).SearchSns(searchSns).FiltersTag(filtersTag).FiltersDeviceSeriesType(filtersDeviceSeriesType).Execute()

Get bridge group ungrouped devices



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
	sortsMac := "sortsMac_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	searchMacs := "searchMacs_example" // string | Fuzzy query parameters, support field mac (optional)
	searchNames := "searchNames_example" // string | Fuzzy query parameters, support field name (optional)
	searchModels := "searchModels_example" // string | Fuzzy query parameters, support field model (optional)
	searchSns := "searchSns_example" // string | Fuzzy query parameters, support field sn (optional)
	filtersTag := "filtersTag_example" // string | Filter query parameters, support field tag ID (optional)
	filtersDeviceSeriesType := "filtersDeviceSeriesType_example" // string | Filter query parameters, support field Device series type. 0: basic; 1: pro. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetGridPendingBridgeDevicesBySite(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).SortsMac(sortsMac).SearchMacs(searchMacs).SearchNames(searchNames).SearchModels(searchModels).SearchSns(searchSns).FiltersTag(filtersTag).FiltersDeviceSeriesType(filtersDeviceSeriesType).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetGridPendingBridgeDevicesBySite``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridPendingBridgeDevicesBySite`: OperationResponseGridVODeviceInfo
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetGridPendingBridgeDevicesBySite`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridPendingBridgeDevicesBySiteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **sortsMac** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **searchMacs** | **string** | Fuzzy query parameters, support field mac | 
 **searchNames** | **string** | Fuzzy query parameters, support field name | 
 **searchModels** | **string** | Fuzzy query parameters, support field model | 
 **searchSns** | **string** | Fuzzy query parameters, support field sn | 
 **filtersTag** | **string** | Filter query parameters, support field tag ID | 
 **filtersDeviceSeriesType** | **string** | Filter query parameters, support field Device series type. 0: basic; 1: pro. | 

### Return type

[**OperationResponseGridVODeviceInfo**](OperationResponseGridVODeviceInfo.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridPendingDevicesBySite

> OperationResponseGridVODeviceInfo GetGridPendingDevicesBySite(ctx, omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()

Get adoptable device list of target site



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
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field name,mac,ip. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetGridPendingDevicesBySite(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetGridPendingDevicesBySite``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridPendingDevicesBySite`: OperationResponseGridVODeviceInfo
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetGridPendingDevicesBySite`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridPendingDevicesBySiteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **searchKey** | **string** | Fuzzy query parameters, support field name,mac,ip. | 

### Return type

[**OperationResponseGridVODeviceInfo**](OperationResponseGridVODeviceInfo.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridPendingDevicesBySiteWithVms

> OperationResponseDeviceOpenApiGridVODeviceInfo GetGridPendingDevicesBySiteWithVms(ctx, omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()

Get adoptable device list of target site with VMS information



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
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field name,mac,ip. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetGridPendingDevicesBySiteWithVms(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetGridPendingDevicesBySiteWithVms``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridPendingDevicesBySiteWithVms`: OperationResponseDeviceOpenApiGridVODeviceInfo
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetGridPendingDevicesBySiteWithVms`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridPendingDevicesBySiteWithVmsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **searchKey** | **string** | Fuzzy query parameters, support field name,mac,ip. | 

### Return type

[**OperationResponseDeviceOpenApiGridVODeviceInfo**](OperationResponseDeviceOpenApiGridVODeviceInfo.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridRebootScheduleDevicesBySite

> OperationResponseAdoptedDeviceGridVORebootScheduleDeviceInfo GetGridRebootScheduleDevicesBySite(ctx, omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).FiltersTag(filtersTag).Execute()

Get adopted devices list for rebootSchedule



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
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field name,mac,ip. (optional)
	filtersTag := "filtersTag_example" // string | Filter query parameters, support field tag name (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetGridRebootScheduleDevicesBySite(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).FiltersTag(filtersTag).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetGridRebootScheduleDevicesBySite``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridRebootScheduleDevicesBySite`: OperationResponseAdoptedDeviceGridVORebootScheduleDeviceInfo
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetGridRebootScheduleDevicesBySite`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridRebootScheduleDevicesBySiteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **searchKey** | **string** | Fuzzy query parameters, support field name,mac,ip. | 
 **filtersTag** | **string** | Filter query parameters, support field tag name | 

### Return type

[**OperationResponseAdoptedDeviceGridVORebootScheduleDeviceInfo**](OperationResponseAdoptedDeviceGridVORebootScheduleDeviceInfo.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetManuallyUpgradeRes

> OperationResponseUpgradeRes GetManuallyUpgradeRes(ctx, omadacId, siteId, taskId).Execute()

Get the result of the given manually upgrade task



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
	taskId := "taskId_example" // string | Task ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetManuallyUpgradeRes(context.Background(), omadacId, siteId, taskId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetManuallyUpgradeRes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetManuallyUpgradeRes`: OperationResponseUpgradeRes
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetManuallyUpgradeRes`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**taskId** | **string** | Task ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetManuallyUpgradeResRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseUpgradeRes**](OperationResponseUpgradeRes.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMoveSiteProcess

> OperationResponseWithoutResult GetMoveSiteProcess(ctx, omadacId, siteId, moveSiteId).Execute()

Get batch move site process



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
	moveSiteId := "moveSiteId_example" // string | Move Site ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetMoveSiteProcess(context.Background(), omadacId, siteId, moveSiteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetMoveSiteProcess``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMoveSiteProcess`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetMoveSiteProcess`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**moveSiteId** | **string** | Move Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetMoveSiteProcessRequest struct via the builder pattern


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


## GetOnlineTimeline

> OperationResponseTimelineOpenApiVO GetOnlineTimeline(ctx, omadacId, siteId, deviceMac).Execute()

Get device online timeline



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetOnlineTimeline(context.Background(), omadacId, siteId, deviceMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetOnlineTimeline``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOnlineTimeline`: OperationResponseTimelineOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetOnlineTimeline`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOnlineTimelineRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseTimelineOpenApiVO**](OperationResponseTimelineOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOnlineUpgradeRes

> OperationResponseOnlineUpgradeRes GetOnlineUpgradeRes(ctx, omadacId, siteId, deviceMac).Execute()

Get online upgrade result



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetOnlineUpgradeRes(context.Background(), omadacId, siteId, deviceMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetOnlineUpgradeRes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOnlineUpgradeRes`: OperationResponseOnlineUpgradeRes
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetOnlineUpgradeRes`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOnlineUpgradeResRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseOnlineUpgradeRes**](OperationResponseOnlineUpgradeRes.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetPendingDeviceForReplace

> OperationResponseGridVODeviceInfo GetPendingDeviceForReplace(ctx, omadacId, siteId, deviceMac).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()

Get adoptable device list for replace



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field name,mac,ip. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetPendingDeviceForReplace(context.Background(), omadacId, siteId, deviceMac).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetPendingDeviceForReplace``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPendingDeviceForReplace`: OperationResponseGridVODeviceInfo
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetPendingDeviceForReplace`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetPendingDeviceForReplaceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **searchKey** | **string** | Fuzzy query parameters, support field name,mac,ip. | 

### Return type

[**OperationResponseGridVODeviceInfo**](OperationResponseGridVODeviceInfo.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetReplaceRecord

> OperationResponseDeviceReplaceSettingVO GetReplaceRecord(ctx, omadacId, siteId, deviceMac).Execute()

Get replace record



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetReplaceRecord(context.Background(), omadacId, siteId, deviceMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetReplaceRecord``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetReplaceRecord`: OperationResponseDeviceReplaceSettingVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetReplaceRecord`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetReplaceRecordRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseDeviceReplaceSettingVO**](OperationResponseDeviceReplaceSettingVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetRollingUpgradeRes

> OperationResponseRollingUpgradeRes GetRollingUpgradeRes(ctx, omadacId, siteId, taskId).Execute()

Get the result of the given rolling upgrade task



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
	taskId := "taskId_example" // string | Task ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetRollingUpgradeRes(context.Background(), omadacId, siteId, taskId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetRollingUpgradeRes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetRollingUpgradeRes`: OperationResponseRollingUpgradeRes
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetRollingUpgradeRes`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**taskId** | **string** | Task ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetRollingUpgradeResRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseRollingUpgradeRes**](OperationResponseRollingUpgradeRes.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSingleForgetProcess

> OperationResponseWithoutResult GetSingleForgetProcess(ctx, omadacId, siteId, deviceMac, forgetId).Execute()

Get forget process of device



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	forgetId := "forgetId_example" // string | Forget ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetSingleForgetProcess(context.Background(), omadacId, siteId, deviceMac, forgetId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetSingleForgetProcess``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSingleForgetProcess`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetSingleForgetProcess`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 
**forgetId** | **string** | Forget ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSingleForgetProcessRequest struct via the builder pattern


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


## GetSingleMoveSiteProcess

> OperationResponseWithoutResult GetSingleMoveSiteProcess(ctx, omadacId, siteId, deviceMac, moveSiteId).Execute()

Get move site process of device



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	moveSiteId := "moveSiteId_example" // string | Move Site ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetSingleMoveSiteProcess(context.Background(), omadacId, siteId, deviceMac, moveSiteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetSingleMoveSiteProcess``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSingleMoveSiteProcess`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetSingleMoveSiteProcess`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 
**moveSiteId** | **string** | Move Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSingleMoveSiteProcessRequest struct via the builder pattern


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


## GetSiteDeviceStatForFilter

> OperationResponseListDeviceColumnsFilterStatVO GetSiteDeviceStatForFilter(ctx, omadacId, siteId).Execute()

Query the statistics of the filter list for site devices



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
	resp, r, err := apiClient.DeviceAPI.GetSiteDeviceStatForFilter(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetSiteDeviceStatForFilter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSiteDeviceStatForFilter`: OperationResponseListDeviceColumnsFilterStatVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetSiteDeviceStatForFilter`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSiteDeviceStatForFilterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseListDeviceColumnsFilterStatVO**](OperationResponseListDeviceColumnsFilterStatVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTags

> OperationResponseListTagRespOpenApiVO GetTags(ctx, omadacId, siteId).Execute()

Get tag list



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
	resp, r, err := apiClient.DeviceAPI.GetTags(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetTags``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTags`: OperationResponseListTagRespOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetTags`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTagsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseListTagRespOpenApiVO**](OperationResponseListTagRespOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetUplinkDeviceInfo

> OperationResponseListDeviceUplinkOpenApiVO GetUplinkDeviceInfo(ctx, omadacId, siteId).QueryDeviceUplinkOpenApiVO(queryDeviceUplinkOpenApiVO).Execute()

Query uplink information for specified device MAC addresses under the site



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
	queryDeviceUplinkOpenApiVO := *openapiclient.NewQueryDeviceUplinkOpenApiVO() // QueryDeviceUplinkOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.GetUplinkDeviceInfo(context.Background(), omadacId, siteId).QueryDeviceUplinkOpenApiVO(queryDeviceUplinkOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.GetUplinkDeviceInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetUplinkDeviceInfo`: OperationResponseListDeviceUplinkOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.GetUplinkDeviceInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetUplinkDeviceInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **queryDeviceUplinkOpenApiVO** | [**QueryDeviceUplinkOpenApiVO**](QueryDeviceUplinkOpenApiVO.md) |  | 

### Return type

[**OperationResponseListDeviceUplinkOpenApiVO**](OperationResponseListDeviceUplinkOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## LocateDevice

> OperationResponseWithoutResult LocateDevice(ctx, omadacId, siteId, deviceMac).LocateDeviceRequest(locateDeviceRequest).Execute()

Locate device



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	locateDeviceRequest := *openapiclient.NewLocateDeviceRequest() // LocateDeviceRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.LocateDevice(context.Background(), omadacId, siteId, deviceMac).LocateDeviceRequest(locateDeviceRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.LocateDevice``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `LocateDevice`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.LocateDevice`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiLocateDeviceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **locateDeviceRequest** | [**LocateDeviceRequest**](LocateDeviceRequest.md) |  | 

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


## LocatePorts

> OperationResponseLocateOswPortsResultOpenApiVO LocatePorts(ctx, omadacId, siteId).LocateOswPortsOpenApiVO(locateOswPortsOpenApiVO).Execute()

Locate multiple ports of multiple switches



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
	locateOswPortsOpenApiVO := *openapiclient.NewLocateOswPortsOpenApiVO(false) // LocateOswPortsOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.LocatePorts(context.Background(), omadacId, siteId).LocateOswPortsOpenApiVO(locateOswPortsOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.LocatePorts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `LocatePorts`: OperationResponseLocateOswPortsResultOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.LocatePorts`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiLocatePortsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **locateOswPortsOpenApiVO** | [**LocateOswPortsOpenApiVO**](LocateOswPortsOpenApiVO.md) |  | 

### Return type

[**OperationResponseLocateOswPortsResultOpenApiVO**](OperationResponseLocateOswPortsResultOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ManuallyUpgrade

> OperationResponseUpgradeTask ManuallyUpgrade(ctx, omadacId, siteId).UpgradeRequest(upgradeRequest).Execute()

Start manually upgrade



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
	upgradeRequest := *openapiclient.NewUpgradeRequest() // UpgradeRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.ManuallyUpgrade(context.Background(), omadacId, siteId).UpgradeRequest(upgradeRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.ManuallyUpgrade``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ManuallyUpgrade`: OperationResponseUpgradeTask
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.ManuallyUpgrade`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiManuallyUpgradeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **upgradeRequest** | [**UpgradeRequest**](UpgradeRequest.md) |  | 

### Return type

[**OperationResponseUpgradeTask**](OperationResponseUpgradeTask.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ManuallyUpgradeNew

> OperationResponseUpgradeTask ManuallyUpgradeNew(ctx, omadacId, siteId).UpgradeRequest(upgradeRequest).Execute()

Start manually upgrade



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
	upgradeRequest := *openapiclient.NewUpgradeRequest() // UpgradeRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.ManuallyUpgradeNew(context.Background(), omadacId, siteId).UpgradeRequest(upgradeRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.ManuallyUpgradeNew``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ManuallyUpgradeNew`: OperationResponseUpgradeTask
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.ManuallyUpgradeNew`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiManuallyUpgradeNewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **upgradeRequest** | [**UpgradeRequest**](UpgradeRequest.md) |  | 

### Return type

[**OperationResponseUpgradeTask**](OperationResponseUpgradeTask.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifyDeviceRememberMe

> OperationResponseWithoutResult ModifyDeviceRememberMe(ctx, omadacId, siteId, deviceMac).DeviceRememberConfig(deviceRememberConfig).Execute()

Modify device remember config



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	deviceRememberConfig := *openapiclient.NewDeviceRememberConfig() // DeviceRememberConfig | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.ModifyDeviceRememberMe(context.Background(), omadacId, siteId, deviceMac).DeviceRememberConfig(deviceRememberConfig).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.ModifyDeviceRememberMe``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyDeviceRememberMe`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.ModifyDeviceRememberMe`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyDeviceRememberMeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **deviceRememberConfig** | [**DeviceRememberConfig**](DeviceRememberConfig.md) |  | 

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


## ModifyReplaceRecord

> OperationResponseWithoutResult ModifyReplaceRecord(ctx, omadacId, siteId, deviceMac).DeviceReplaceSettingVO(deviceReplaceSettingVO).Execute()

Modify replace record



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	deviceReplaceSettingVO := *openapiclient.NewDeviceReplaceSettingVO() // DeviceReplaceSettingVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.ModifyReplaceRecord(context.Background(), omadacId, siteId, deviceMac).DeviceReplaceSettingVO(deviceReplaceSettingVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.ModifyReplaceRecord``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyReplaceRecord`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.ModifyReplaceRecord`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyReplaceRecordRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **deviceReplaceSettingVO** | [**DeviceReplaceSettingVO**](DeviceReplaceSettingVO.md) |  | 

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


## ModifyTag

> OperationResponseWithoutResult ModifyTag(ctx, omadacId, siteId).ModifyTagOpenApiVO(modifyTagOpenApiVO).Execute()

Modify an existing tag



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
	modifyTagOpenApiVO := *openapiclient.NewModifyTagOpenApiVO("Name_example", "TagId_example") // ModifyTagOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.ModifyTag(context.Background(), omadacId, siteId).ModifyTagOpenApiVO(modifyTagOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.ModifyTag``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyTag`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.ModifyTag`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyTagRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **modifyTagOpenApiVO** | [**ModifyTagOpenApiVO**](ModifyTagOpenApiVO.md) |  | 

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


## MoveSite

> OperationResponseWithoutResult MoveSite(ctx, omadacId, siteId, deviceMac).DeviceMoveSiteOpenApiVO(deviceMoveSiteOpenApiVO).Execute()

Move site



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	deviceMoveSiteOpenApiVO := *openapiclient.NewDeviceMoveSiteOpenApiVO("TargetSite_example") // DeviceMoveSiteOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.MoveSite(context.Background(), omadacId, siteId, deviceMac).DeviceMoveSiteOpenApiVO(deviceMoveSiteOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.MoveSite``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MoveSite`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.MoveSite`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiMoveSiteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **deviceMoveSiteOpenApiVO** | [**DeviceMoveSiteOpenApiVO**](DeviceMoveSiteOpenApiVO.md) |  | 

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


## MoveSiteForAps

> OperationResponseMoveSiteIdOpenApiVO MoveSiteForAps(ctx, omadacId, siteId).ApMoveSiteOpenApiVO(apMoveSiteOpenApiVO).Execute()

Move APs to another site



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
	apMoveSiteOpenApiVO := *openapiclient.NewApMoveSiteOpenApiVO("TargetSite_example") // ApMoveSiteOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.MoveSiteForAps(context.Background(), omadacId, siteId).ApMoveSiteOpenApiVO(apMoveSiteOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.MoveSiteForAps``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MoveSiteForAps`: OperationResponseMoveSiteIdOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.MoveSiteForAps`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiMoveSiteForApsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apMoveSiteOpenApiVO** | [**ApMoveSiteOpenApiVO**](ApMoveSiteOpenApiVO.md) |  | 

### Return type

[**OperationResponseMoveSiteIdOpenApiVO**](OperationResponseMoveSiteIdOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## OnlineCheckUpgrade

> OperationResponseUpgradeTask OnlineCheckUpgrade(ctx, omadacId, siteId).Execute()

Start check latest firmware for all devices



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
	resp, r, err := apiClient.DeviceAPI.OnlineCheckUpgrade(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.OnlineCheckUpgrade``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `OnlineCheckUpgrade`: OperationResponseUpgradeTask
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.OnlineCheckUpgrade`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiOnlineCheckUpgradeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseUpgradeTask**](OperationResponseUpgradeTask.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## OnlineCheckUpgradeNew

> OperationResponseUpgradeTask OnlineCheckUpgradeNew(ctx, omadacId, siteId).Execute()

Start check latest firmware for all devices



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
	resp, r, err := apiClient.DeviceAPI.OnlineCheckUpgradeNew(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.OnlineCheckUpgradeNew``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `OnlineCheckUpgradeNew`: OperationResponseUpgradeTask
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.OnlineCheckUpgradeNew`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiOnlineCheckUpgradeNewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseUpgradeTask**](OperationResponseUpgradeTask.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## OnlineRollingUpgrade

> OperationResponseUpgradeTask OnlineRollingUpgrade(ctx, omadacId, siteId).RollingUpgradeRequest(rollingUpgradeRequest).Execute()

Start batch rolling upgrade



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
	rollingUpgradeRequest := *openapiclient.NewRollingUpgradeRequest() // RollingUpgradeRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.OnlineRollingUpgrade(context.Background(), omadacId, siteId).RollingUpgradeRequest(rollingUpgradeRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.OnlineRollingUpgrade``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `OnlineRollingUpgrade`: OperationResponseUpgradeTask
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.OnlineRollingUpgrade`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiOnlineRollingUpgradeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **rollingUpgradeRequest** | [**RollingUpgradeRequest**](RollingUpgradeRequest.md) |  | 

### Return type

[**OperationResponseUpgradeTask**](OperationResponseUpgradeTask.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## OnlineRollingUpgradeByQuery

> OperationResponseUpgradeTask OnlineRollingUpgradeByQuery(ctx, omadacId, siteId).RollingUpgradeRequest(rollingUpgradeRequest).FiltersEcspFirstVersion(filtersEcspFirstVersion).Execute()

Start batch rolling upgrade By Query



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
	rollingUpgradeRequest := *openapiclient.NewRollingUpgradeRequest() // RollingUpgradeRequest | 
	filtersEcspFirstVersion := "filtersEcspFirstVersion_example" // string | Filter query parameters, support field ecsp first version. 1: ecsp v1; 2: ecsp v2 (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.OnlineRollingUpgradeByQuery(context.Background(), omadacId, siteId).RollingUpgradeRequest(rollingUpgradeRequest).FiltersEcspFirstVersion(filtersEcspFirstVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.OnlineRollingUpgradeByQuery``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `OnlineRollingUpgradeByQuery`: OperationResponseUpgradeTask
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.OnlineRollingUpgradeByQuery`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiOnlineRollingUpgradeByQueryRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **rollingUpgradeRequest** | [**RollingUpgradeRequest**](RollingUpgradeRequest.md) |  | 
 **filtersEcspFirstVersion** | **string** | Filter query parameters, support field ecsp first version. 1: ecsp v1; 2: ecsp v2 | 

### Return type

[**OperationResponseUpgradeTask**](OperationResponseUpgradeTask.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## OnlineRollingUpgradeByQueryNew

> OperationResponseUpgradeTask OnlineRollingUpgradeByQueryNew(ctx, omadacId, siteId).RollingUpgradeRequest(rollingUpgradeRequest).FiltersEcspFirstVersion(filtersEcspFirstVersion).Execute()

Start batch rolling upgrade by query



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
	rollingUpgradeRequest := *openapiclient.NewRollingUpgradeRequest() // RollingUpgradeRequest | 
	filtersEcspFirstVersion := "filtersEcspFirstVersion_example" // string | Filter query parameters, support field ecsp first version. 1: ecsp v1; 2: ecsp v2 (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.OnlineRollingUpgradeByQueryNew(context.Background(), omadacId, siteId).RollingUpgradeRequest(rollingUpgradeRequest).FiltersEcspFirstVersion(filtersEcspFirstVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.OnlineRollingUpgradeByQueryNew``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `OnlineRollingUpgradeByQueryNew`: OperationResponseUpgradeTask
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.OnlineRollingUpgradeByQueryNew`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiOnlineRollingUpgradeByQueryNewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **rollingUpgradeRequest** | [**RollingUpgradeRequest**](RollingUpgradeRequest.md) |  | 
 **filtersEcspFirstVersion** | **string** | Filter query parameters, support field ecsp first version. 1: ecsp v1; 2: ecsp v2 | 

### Return type

[**OperationResponseUpgradeTask**](OperationResponseUpgradeTask.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## OnlineRollingUpgradeNew

> OperationResponseUpgradeTask OnlineRollingUpgradeNew(ctx, omadacId, siteId).RollingUpgradeRequest(rollingUpgradeRequest).Execute()

Start batch rolling upgrade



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
	rollingUpgradeRequest := *openapiclient.NewRollingUpgradeRequest() // RollingUpgradeRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.OnlineRollingUpgradeNew(context.Background(), omadacId, siteId).RollingUpgradeRequest(rollingUpgradeRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.OnlineRollingUpgradeNew``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `OnlineRollingUpgradeNew`: OperationResponseUpgradeTask
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.OnlineRollingUpgradeNew`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiOnlineRollingUpgradeNewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **rollingUpgradeRequest** | [**RollingUpgradeRequest**](RollingUpgradeRequest.md) |  | 

### Return type

[**OperationResponseUpgradeTask**](OperationResponseUpgradeTask.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## OnlineUpgrade

> OperationResponseWithoutResult OnlineUpgrade(ctx, omadacId, siteId, deviceMac).Execute()

Start online upgrade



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.OnlineUpgrade(context.Background(), omadacId, siteId, deviceMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.OnlineUpgrade``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `OnlineUpgrade`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.OnlineUpgrade`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiOnlineUpgradeRequest struct via the builder pattern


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


## RebootDevice

> OperationResponseWithoutResult RebootDevice(ctx, omadacId, siteId, deviceMac).Execute()

Reboot device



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.RebootDevice(context.Background(), omadacId, siteId, deviceMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.RebootDevice``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RebootDevice`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.RebootDevice`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiRebootDeviceRequest struct via the builder pattern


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


## RetryAddDevice

> OperationResponseRetryAddDeviceRespOpenApiVO RetryAddDevice(ctx, omadacId, siteId, deviceMac).RetryAddDeviceOpenApiVO(retryAddDeviceOpenApiVO).Execute()

Retry add device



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	retryAddDeviceOpenApiVO := *openapiclient.NewRetryAddDeviceOpenApiVO() // RetryAddDeviceOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.RetryAddDevice(context.Background(), omadacId, siteId, deviceMac).RetryAddDeviceOpenApiVO(retryAddDeviceOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.RetryAddDevice``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RetryAddDevice`: OperationResponseRetryAddDeviceRespOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.RetryAddDevice`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiRetryAddDeviceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **retryAddDeviceOpenApiVO** | [**RetryAddDeviceOpenApiVO**](RetryAddDeviceOpenApiVO.md) |  | 

### Return type

[**OperationResponseRetryAddDeviceRespOpenApiVO**](OperationResponseRetryAddDeviceRespOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchGlobalDevice

> OperationResponseGlobalSearchResultOpenApiVO SearchGlobalDevice(ctx, omadacId).SearchKey(searchKey).Execute()

Global search for devices returns the devices under the sites that have permissions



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
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field device name, site name.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.SearchGlobalDevice(context.Background(), omadacId).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.SearchGlobalDevice``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchGlobalDevice`: OperationResponseGlobalSearchResultOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.SearchGlobalDevice`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiSearchGlobalDeviceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **searchKey** | **string** | Fuzzy query parameters, support field device name, site name. | 

### Return type

[**OperationResponseGlobalSearchResultOpenApiVO**](OperationResponseGlobalSearchResultOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateDeviceTag

> BatchTagRespOpenApiVO UpdateDeviceTag(ctx, omadacId, siteId).SetTagOpenApiVO(setTagOpenApiVO).Execute()

Set device tag for given devices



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
	setTagOpenApiVO := *openapiclient.NewSetTagOpenApiVO([]string{"TagIds_example"}) // SetTagOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.UpdateDeviceTag(context.Background(), omadacId, siteId).SetTagOpenApiVO(setTagOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.UpdateDeviceTag``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateDeviceTag`: BatchTagRespOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.UpdateDeviceTag`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateDeviceTagRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **setTagOpenApiVO** | [**SetTagOpenApiVO**](SetTagOpenApiVO.md) |  | 

### Return type

[**BatchTagRespOpenApiVO**](BatchTagRespOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateDeviceTagNew

> OperationResponseBatchTagRespOpenApiVO UpdateDeviceTagNew(ctx, omadacId, siteId).SetTagOpenApiVO(setTagOpenApiVO).Execute()

Set device tag for given devices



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
	setTagOpenApiVO := *openapiclient.NewSetTagOpenApiVO([]string{"TagIds_example"}) // SetTagOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.UpdateDeviceTagNew(context.Background(), omadacId, siteId).SetTagOpenApiVO(setTagOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.UpdateDeviceTagNew``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateDeviceTagNew`: OperationResponseBatchTagRespOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.UpdateDeviceTagNew`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateDeviceTagNewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **setTagOpenApiVO** | [**SetTagOpenApiVO**](SetTagOpenApiVO.md) |  | 

### Return type

[**OperationResponseBatchTagRespOpenApiVO**](OperationResponseBatchTagRespOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UploadUpgradeFile

> OperationResponseFile UploadUpgradeFile(ctx, omadacId, siteId).File(file).Execute()

Upload device firmware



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
	file := os.NewFile(1234, "some_file") // *os.File | Upload a file in request body.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.UploadUpgradeFile(context.Background(), omadacId, siteId).File(file).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.UploadUpgradeFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UploadUpgradeFile`: OperationResponseFile
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.UploadUpgradeFile`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUploadUpgradeFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **file** | ***os.File** | Upload a file in request body. | 

### Return type

[**OperationResponseFile**](OperationResponseFile.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UploadUpgradeFileNew

> OperationResponseFile UploadUpgradeFileNew(ctx, omadacId, siteId).File(file).Execute()

Upload device firmware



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
	file := os.NewFile(1234, "some_file") // *os.File | Upload a file in request body.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeviceAPI.UploadUpgradeFileNew(context.Background(), omadacId, siteId).File(file).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeviceAPI.UploadUpgradeFileNew``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UploadUpgradeFileNew`: OperationResponseFile
	fmt.Fprintf(os.Stdout, "Response from `DeviceAPI.UploadUpgradeFileNew`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUploadUpgradeFileNewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **file** | ***os.File** | Upload a file in request body. | 

### Return type

[**OperationResponseFile**](OperationResponseFile.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

