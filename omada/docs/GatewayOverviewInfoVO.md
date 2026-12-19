# GatewayOverviewInfoVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CloudAccess** | Pointer to **bool** | Indicates whether cloud access is enabled. | [optional] 
**DeviceMac** | Pointer to **string** | The MAC address of the device. | [optional] 
**DeviceName** | Pointer to **string** | The name of the device. | [optional] 
**GatewayExisted** | Pointer to **bool** | Indicates whether the gateway exists. | [optional] 
**HostName** | Pointer to **string** | The IP of the primary LAN Network | [optional] 
**Model** | Pointer to **string** | The model of the device. | [optional] 
**ModelVersion** | Pointer to **string** | The modelVersion of the device. | [optional] 
**Status** | Pointer to **int32** | The status of cloud access. | [optional] 
**Uptime** | Pointer to **int64** | The uptime of the device. | [optional] 
**UsedCpu** | Pointer to **int32** | The CPU usage of the device. | [optional] 
**UsedMem** | Pointer to **int32** | The memory usage of the device. | [optional] 

## Methods

### NewGatewayOverviewInfoVO

`func NewGatewayOverviewInfoVO() *GatewayOverviewInfoVO`

NewGatewayOverviewInfoVO instantiates a new GatewayOverviewInfoVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGatewayOverviewInfoVOWithDefaults

`func NewGatewayOverviewInfoVOWithDefaults() *GatewayOverviewInfoVO`

NewGatewayOverviewInfoVOWithDefaults instantiates a new GatewayOverviewInfoVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCloudAccess

`func (o *GatewayOverviewInfoVO) GetCloudAccess() bool`

GetCloudAccess returns the CloudAccess field if non-nil, zero value otherwise.

### GetCloudAccessOk

`func (o *GatewayOverviewInfoVO) GetCloudAccessOk() (*bool, bool)`

GetCloudAccessOk returns a tuple with the CloudAccess field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudAccess

`func (o *GatewayOverviewInfoVO) SetCloudAccess(v bool)`

SetCloudAccess sets CloudAccess field to given value.

### HasCloudAccess

`func (o *GatewayOverviewInfoVO) HasCloudAccess() bool`

HasCloudAccess returns a boolean if a field has been set.

### GetDeviceMac

`func (o *GatewayOverviewInfoVO) GetDeviceMac() string`

GetDeviceMac returns the DeviceMac field if non-nil, zero value otherwise.

### GetDeviceMacOk

`func (o *GatewayOverviewInfoVO) GetDeviceMacOk() (*string, bool)`

GetDeviceMacOk returns a tuple with the DeviceMac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceMac

`func (o *GatewayOverviewInfoVO) SetDeviceMac(v string)`

SetDeviceMac sets DeviceMac field to given value.

### HasDeviceMac

`func (o *GatewayOverviewInfoVO) HasDeviceMac() bool`

HasDeviceMac returns a boolean if a field has been set.

### GetDeviceName

`func (o *GatewayOverviewInfoVO) GetDeviceName() string`

GetDeviceName returns the DeviceName field if non-nil, zero value otherwise.

### GetDeviceNameOk

`func (o *GatewayOverviewInfoVO) GetDeviceNameOk() (*string, bool)`

GetDeviceNameOk returns a tuple with the DeviceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceName

`func (o *GatewayOverviewInfoVO) SetDeviceName(v string)`

SetDeviceName sets DeviceName field to given value.

### HasDeviceName

`func (o *GatewayOverviewInfoVO) HasDeviceName() bool`

HasDeviceName returns a boolean if a field has been set.

### GetGatewayExisted

`func (o *GatewayOverviewInfoVO) GetGatewayExisted() bool`

GetGatewayExisted returns the GatewayExisted field if non-nil, zero value otherwise.

### GetGatewayExistedOk

`func (o *GatewayOverviewInfoVO) GetGatewayExistedOk() (*bool, bool)`

GetGatewayExistedOk returns a tuple with the GatewayExisted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGatewayExisted

`func (o *GatewayOverviewInfoVO) SetGatewayExisted(v bool)`

SetGatewayExisted sets GatewayExisted field to given value.

### HasGatewayExisted

`func (o *GatewayOverviewInfoVO) HasGatewayExisted() bool`

HasGatewayExisted returns a boolean if a field has been set.

### GetHostName

`func (o *GatewayOverviewInfoVO) GetHostName() string`

GetHostName returns the HostName field if non-nil, zero value otherwise.

### GetHostNameOk

`func (o *GatewayOverviewInfoVO) GetHostNameOk() (*string, bool)`

GetHostNameOk returns a tuple with the HostName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostName

`func (o *GatewayOverviewInfoVO) SetHostName(v string)`

SetHostName sets HostName field to given value.

### HasHostName

`func (o *GatewayOverviewInfoVO) HasHostName() bool`

HasHostName returns a boolean if a field has been set.

### GetModel

`func (o *GatewayOverviewInfoVO) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *GatewayOverviewInfoVO) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *GatewayOverviewInfoVO) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *GatewayOverviewInfoVO) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetModelVersion

`func (o *GatewayOverviewInfoVO) GetModelVersion() string`

GetModelVersion returns the ModelVersion field if non-nil, zero value otherwise.

### GetModelVersionOk

`func (o *GatewayOverviewInfoVO) GetModelVersionOk() (*string, bool)`

GetModelVersionOk returns a tuple with the ModelVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelVersion

`func (o *GatewayOverviewInfoVO) SetModelVersion(v string)`

SetModelVersion sets ModelVersion field to given value.

### HasModelVersion

`func (o *GatewayOverviewInfoVO) HasModelVersion() bool`

HasModelVersion returns a boolean if a field has been set.

### GetStatus

`func (o *GatewayOverviewInfoVO) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GatewayOverviewInfoVO) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GatewayOverviewInfoVO) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *GatewayOverviewInfoVO) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetUptime

`func (o *GatewayOverviewInfoVO) GetUptime() int64`

GetUptime returns the Uptime field if non-nil, zero value otherwise.

### GetUptimeOk

`func (o *GatewayOverviewInfoVO) GetUptimeOk() (*int64, bool)`

GetUptimeOk returns a tuple with the Uptime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUptime

`func (o *GatewayOverviewInfoVO) SetUptime(v int64)`

SetUptime sets Uptime field to given value.

### HasUptime

`func (o *GatewayOverviewInfoVO) HasUptime() bool`

HasUptime returns a boolean if a field has been set.

### GetUsedCpu

`func (o *GatewayOverviewInfoVO) GetUsedCpu() int32`

GetUsedCpu returns the UsedCpu field if non-nil, zero value otherwise.

### GetUsedCpuOk

`func (o *GatewayOverviewInfoVO) GetUsedCpuOk() (*int32, bool)`

GetUsedCpuOk returns a tuple with the UsedCpu field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsedCpu

`func (o *GatewayOverviewInfoVO) SetUsedCpu(v int32)`

SetUsedCpu sets UsedCpu field to given value.

### HasUsedCpu

`func (o *GatewayOverviewInfoVO) HasUsedCpu() bool`

HasUsedCpu returns a boolean if a field has been set.

### GetUsedMem

`func (o *GatewayOverviewInfoVO) GetUsedMem() int32`

GetUsedMem returns the UsedMem field if non-nil, zero value otherwise.

### GetUsedMemOk

`func (o *GatewayOverviewInfoVO) GetUsedMemOk() (*int32, bool)`

GetUsedMemOk returns a tuple with the UsedMem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsedMem

`func (o *GatewayOverviewInfoVO) SetUsedMem(v int32)`

SetUsedMem sets UsedMem field to given value.

### HasUsedMem

`func (o *GatewayOverviewInfoVO) HasUsedMem() bool`

HasUsedMem returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


