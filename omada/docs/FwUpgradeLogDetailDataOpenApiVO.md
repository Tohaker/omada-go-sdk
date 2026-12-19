# FwUpgradeLogDetailDataOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CompoundModel** | Pointer to **string** | Device Model with ModelVersion, specified model will contains its 16-bits code. | [optional] 
**DeviceName** | Pointer to **string** | Device name | [optional] 
**DeviceType** | Pointer to **string** | Device type, should be a value as follows: ap, switch, gateway. | [optional] 
**EndTime** | Pointer to **int64** | Update process end time if not pending. | [optional] 
**Mac** | Pointer to **string** | Device mac | [optional] 
**Model** | Pointer to **string** | Device model. | [optional] 
**ModelVersion** | Pointer to **string** | Model version. | [optional] 
**Msg** | Pointer to **string** | Failure reason if update failed. | [optional] 
**OrgVersion** | Pointer to **string** | Firmware version that the device used before update. | [optional] 
**SeriesId** | Pointer to **string** | Model Identity. | [optional] 
**ShowModel** | Pointer to **string** | Device model with model version. | [optional] 
**SiteId** | Pointer to **string** | Id of the Site that the device is adopted by. | [optional] 
**SiteName** | Pointer to **string** | Name of the Site that the device is adopted by. | [optional] 
**Status** | Pointer to **int32** | Update status, should be a value as follows: 0(successful), 1(failed), 2(pending) | [optional] 
**TargetVersion** | Pointer to **string** | Firmware version that the device try to update to. | [optional] 

## Methods

### NewFwUpgradeLogDetailDataOpenApiVO

`func NewFwUpgradeLogDetailDataOpenApiVO() *FwUpgradeLogDetailDataOpenApiVO`

NewFwUpgradeLogDetailDataOpenApiVO instantiates a new FwUpgradeLogDetailDataOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFwUpgradeLogDetailDataOpenApiVOWithDefaults

`func NewFwUpgradeLogDetailDataOpenApiVOWithDefaults() *FwUpgradeLogDetailDataOpenApiVO`

NewFwUpgradeLogDetailDataOpenApiVOWithDefaults instantiates a new FwUpgradeLogDetailDataOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompoundModel

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetCompoundModel() string`

GetCompoundModel returns the CompoundModel field if non-nil, zero value otherwise.

### GetCompoundModelOk

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetCompoundModelOk() (*string, bool)`

GetCompoundModelOk returns a tuple with the CompoundModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompoundModel

`func (o *FwUpgradeLogDetailDataOpenApiVO) SetCompoundModel(v string)`

SetCompoundModel sets CompoundModel field to given value.

### HasCompoundModel

`func (o *FwUpgradeLogDetailDataOpenApiVO) HasCompoundModel() bool`

HasCompoundModel returns a boolean if a field has been set.

### GetDeviceName

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetDeviceName() string`

GetDeviceName returns the DeviceName field if non-nil, zero value otherwise.

### GetDeviceNameOk

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetDeviceNameOk() (*string, bool)`

GetDeviceNameOk returns a tuple with the DeviceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceName

`func (o *FwUpgradeLogDetailDataOpenApiVO) SetDeviceName(v string)`

SetDeviceName sets DeviceName field to given value.

### HasDeviceName

`func (o *FwUpgradeLogDetailDataOpenApiVO) HasDeviceName() bool`

HasDeviceName returns a boolean if a field has been set.

### GetDeviceType

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetDeviceType() string`

GetDeviceType returns the DeviceType field if non-nil, zero value otherwise.

### GetDeviceTypeOk

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetDeviceTypeOk() (*string, bool)`

GetDeviceTypeOk returns a tuple with the DeviceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceType

`func (o *FwUpgradeLogDetailDataOpenApiVO) SetDeviceType(v string)`

SetDeviceType sets DeviceType field to given value.

### HasDeviceType

`func (o *FwUpgradeLogDetailDataOpenApiVO) HasDeviceType() bool`

HasDeviceType returns a boolean if a field has been set.

### GetEndTime

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetEndTime() int64`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetEndTimeOk() (*int64, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *FwUpgradeLogDetailDataOpenApiVO) SetEndTime(v int64)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *FwUpgradeLogDetailDataOpenApiVO) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.

### GetMac

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *FwUpgradeLogDetailDataOpenApiVO) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *FwUpgradeLogDetailDataOpenApiVO) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetModel

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *FwUpgradeLogDetailDataOpenApiVO) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *FwUpgradeLogDetailDataOpenApiVO) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetModelVersion

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetModelVersion() string`

GetModelVersion returns the ModelVersion field if non-nil, zero value otherwise.

### GetModelVersionOk

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetModelVersionOk() (*string, bool)`

GetModelVersionOk returns a tuple with the ModelVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelVersion

`func (o *FwUpgradeLogDetailDataOpenApiVO) SetModelVersion(v string)`

SetModelVersion sets ModelVersion field to given value.

### HasModelVersion

`func (o *FwUpgradeLogDetailDataOpenApiVO) HasModelVersion() bool`

HasModelVersion returns a boolean if a field has been set.

### GetMsg

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetMsg() string`

GetMsg returns the Msg field if non-nil, zero value otherwise.

### GetMsgOk

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetMsgOk() (*string, bool)`

GetMsgOk returns a tuple with the Msg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMsg

`func (o *FwUpgradeLogDetailDataOpenApiVO) SetMsg(v string)`

SetMsg sets Msg field to given value.

### HasMsg

`func (o *FwUpgradeLogDetailDataOpenApiVO) HasMsg() bool`

HasMsg returns a boolean if a field has been set.

### GetOrgVersion

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetOrgVersion() string`

GetOrgVersion returns the OrgVersion field if non-nil, zero value otherwise.

### GetOrgVersionOk

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetOrgVersionOk() (*string, bool)`

GetOrgVersionOk returns a tuple with the OrgVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgVersion

`func (o *FwUpgradeLogDetailDataOpenApiVO) SetOrgVersion(v string)`

SetOrgVersion sets OrgVersion field to given value.

### HasOrgVersion

`func (o *FwUpgradeLogDetailDataOpenApiVO) HasOrgVersion() bool`

HasOrgVersion returns a boolean if a field has been set.

### GetSeriesId

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetSeriesId() string`

GetSeriesId returns the SeriesId field if non-nil, zero value otherwise.

### GetSeriesIdOk

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetSeriesIdOk() (*string, bool)`

GetSeriesIdOk returns a tuple with the SeriesId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeriesId

`func (o *FwUpgradeLogDetailDataOpenApiVO) SetSeriesId(v string)`

SetSeriesId sets SeriesId field to given value.

### HasSeriesId

`func (o *FwUpgradeLogDetailDataOpenApiVO) HasSeriesId() bool`

HasSeriesId returns a boolean if a field has been set.

### GetShowModel

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetShowModel() string`

GetShowModel returns the ShowModel field if non-nil, zero value otherwise.

### GetShowModelOk

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetShowModelOk() (*string, bool)`

GetShowModelOk returns a tuple with the ShowModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowModel

`func (o *FwUpgradeLogDetailDataOpenApiVO) SetShowModel(v string)`

SetShowModel sets ShowModel field to given value.

### HasShowModel

`func (o *FwUpgradeLogDetailDataOpenApiVO) HasShowModel() bool`

HasShowModel returns a boolean if a field has been set.

### GetSiteId

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetSiteId() string`

GetSiteId returns the SiteId field if non-nil, zero value otherwise.

### GetSiteIdOk

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetSiteIdOk() (*string, bool)`

GetSiteIdOk returns a tuple with the SiteId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSiteId

`func (o *FwUpgradeLogDetailDataOpenApiVO) SetSiteId(v string)`

SetSiteId sets SiteId field to given value.

### HasSiteId

`func (o *FwUpgradeLogDetailDataOpenApiVO) HasSiteId() bool`

HasSiteId returns a boolean if a field has been set.

### GetSiteName

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetSiteName() string`

GetSiteName returns the SiteName field if non-nil, zero value otherwise.

### GetSiteNameOk

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetSiteNameOk() (*string, bool)`

GetSiteNameOk returns a tuple with the SiteName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSiteName

`func (o *FwUpgradeLogDetailDataOpenApiVO) SetSiteName(v string)`

SetSiteName sets SiteName field to given value.

### HasSiteName

`func (o *FwUpgradeLogDetailDataOpenApiVO) HasSiteName() bool`

HasSiteName returns a boolean if a field has been set.

### GetStatus

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *FwUpgradeLogDetailDataOpenApiVO) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *FwUpgradeLogDetailDataOpenApiVO) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTargetVersion

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetTargetVersion() string`

GetTargetVersion returns the TargetVersion field if non-nil, zero value otherwise.

### GetTargetVersionOk

`func (o *FwUpgradeLogDetailDataOpenApiVO) GetTargetVersionOk() (*string, bool)`

GetTargetVersionOk returns a tuple with the TargetVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetVersion

`func (o *FwUpgradeLogDetailDataOpenApiVO) SetTargetVersion(v string)`

SetTargetVersion sets TargetVersion field to given value.

### HasTargetVersion

`func (o *FwUpgradeLogDetailDataOpenApiVO) HasTargetVersion() bool`

HasTargetVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


