# FirmwarePoolListOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]DeviceFwUpgradeInfoOpenApiVO**](DeviceFwUpgradeInfoOpenApiVO.md) | Model type info for all the devices adopted by the organization. | [optional] 
**DeviceStats** | Pointer to [**DeviceStatsInFwPoolOpenApiVO**](DeviceStatsInFwPoolOpenApiVO.md) | Device statistic for the different device type. | [optional] 

## Methods

### NewFirmwarePoolListOpenApiVO

`func NewFirmwarePoolListOpenApiVO() *FirmwarePoolListOpenApiVO`

NewFirmwarePoolListOpenApiVO instantiates a new FirmwarePoolListOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFirmwarePoolListOpenApiVOWithDefaults

`func NewFirmwarePoolListOpenApiVOWithDefaults() *FirmwarePoolListOpenApiVO`

NewFirmwarePoolListOpenApiVOWithDefaults instantiates a new FirmwarePoolListOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *FirmwarePoolListOpenApiVO) GetData() []DeviceFwUpgradeInfoOpenApiVO`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *FirmwarePoolListOpenApiVO) GetDataOk() (*[]DeviceFwUpgradeInfoOpenApiVO, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *FirmwarePoolListOpenApiVO) SetData(v []DeviceFwUpgradeInfoOpenApiVO)`

SetData sets Data field to given value.

### HasData

`func (o *FirmwarePoolListOpenApiVO) HasData() bool`

HasData returns a boolean if a field has been set.

### GetDeviceStats

`func (o *FirmwarePoolListOpenApiVO) GetDeviceStats() DeviceStatsInFwPoolOpenApiVO`

GetDeviceStats returns the DeviceStats field if non-nil, zero value otherwise.

### GetDeviceStatsOk

`func (o *FirmwarePoolListOpenApiVO) GetDeviceStatsOk() (*DeviceStatsInFwPoolOpenApiVO, bool)`

GetDeviceStatsOk returns a tuple with the DeviceStats field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceStats

`func (o *FirmwarePoolListOpenApiVO) SetDeviceStats(v DeviceStatsInFwPoolOpenApiVO)`

SetDeviceStats sets DeviceStats field to given value.

### HasDeviceStats

`func (o *FirmwarePoolListOpenApiVO) HasDeviceStats() bool`

HasDeviceStats returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


