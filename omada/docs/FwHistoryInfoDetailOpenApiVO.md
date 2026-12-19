# FwHistoryInfoDetailOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CompoundModel** | Pointer to **string** | Device Model with ModelVersion, specified model will contains its 16-bits code. | [optional] 
**CurrentChannel** | Pointer to **int32** | Release channel of firmware version, should be a value as follows: 0(stable), 1(release candidate), 2(early access). | [optional] 
**DeviceNum** | Pointer to **int32** | Device count that can update to this firmware version. | [optional] 
**DeviceType** | Pointer to **string** | Device type, should be a value as follows: ap, switch, gateway. | [optional] 
**Id** | Pointer to **string** | Model Identity. | [optional] 
**Mixed** | Pointer to **bool** | Whether there are different firmware versions for the same compound model. If true, all the firmware version should be queried from openapi &#39;Get device detail info of designated compound model&#39; | [optional] 
**ShowModel** | Pointer to **string** | Device model with model version. | [optional] 
**Version** | Pointer to **string** | Firmware version to update. | [optional] 
**VersionList** | Pointer to [**[]FwVersionBriefInfoOpenApiVO**](FwVersionBriefInfoOpenApiVO.md) | Available firmware version list to update. (greater than current version the device used.) | [optional] 

## Methods

### NewFwHistoryInfoDetailOpenApiVO

`func NewFwHistoryInfoDetailOpenApiVO() *FwHistoryInfoDetailOpenApiVO`

NewFwHistoryInfoDetailOpenApiVO instantiates a new FwHistoryInfoDetailOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFwHistoryInfoDetailOpenApiVOWithDefaults

`func NewFwHistoryInfoDetailOpenApiVOWithDefaults() *FwHistoryInfoDetailOpenApiVO`

NewFwHistoryInfoDetailOpenApiVOWithDefaults instantiates a new FwHistoryInfoDetailOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompoundModel

`func (o *FwHistoryInfoDetailOpenApiVO) GetCompoundModel() string`

GetCompoundModel returns the CompoundModel field if non-nil, zero value otherwise.

### GetCompoundModelOk

`func (o *FwHistoryInfoDetailOpenApiVO) GetCompoundModelOk() (*string, bool)`

GetCompoundModelOk returns a tuple with the CompoundModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompoundModel

`func (o *FwHistoryInfoDetailOpenApiVO) SetCompoundModel(v string)`

SetCompoundModel sets CompoundModel field to given value.

### HasCompoundModel

`func (o *FwHistoryInfoDetailOpenApiVO) HasCompoundModel() bool`

HasCompoundModel returns a boolean if a field has been set.

### GetCurrentChannel

`func (o *FwHistoryInfoDetailOpenApiVO) GetCurrentChannel() int32`

GetCurrentChannel returns the CurrentChannel field if non-nil, zero value otherwise.

### GetCurrentChannelOk

`func (o *FwHistoryInfoDetailOpenApiVO) GetCurrentChannelOk() (*int32, bool)`

GetCurrentChannelOk returns a tuple with the CurrentChannel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentChannel

`func (o *FwHistoryInfoDetailOpenApiVO) SetCurrentChannel(v int32)`

SetCurrentChannel sets CurrentChannel field to given value.

### HasCurrentChannel

`func (o *FwHistoryInfoDetailOpenApiVO) HasCurrentChannel() bool`

HasCurrentChannel returns a boolean if a field has been set.

### GetDeviceNum

`func (o *FwHistoryInfoDetailOpenApiVO) GetDeviceNum() int32`

GetDeviceNum returns the DeviceNum field if non-nil, zero value otherwise.

### GetDeviceNumOk

`func (o *FwHistoryInfoDetailOpenApiVO) GetDeviceNumOk() (*int32, bool)`

GetDeviceNumOk returns a tuple with the DeviceNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceNum

`func (o *FwHistoryInfoDetailOpenApiVO) SetDeviceNum(v int32)`

SetDeviceNum sets DeviceNum field to given value.

### HasDeviceNum

`func (o *FwHistoryInfoDetailOpenApiVO) HasDeviceNum() bool`

HasDeviceNum returns a boolean if a field has been set.

### GetDeviceType

`func (o *FwHistoryInfoDetailOpenApiVO) GetDeviceType() string`

GetDeviceType returns the DeviceType field if non-nil, zero value otherwise.

### GetDeviceTypeOk

`func (o *FwHistoryInfoDetailOpenApiVO) GetDeviceTypeOk() (*string, bool)`

GetDeviceTypeOk returns a tuple with the DeviceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceType

`func (o *FwHistoryInfoDetailOpenApiVO) SetDeviceType(v string)`

SetDeviceType sets DeviceType field to given value.

### HasDeviceType

`func (o *FwHistoryInfoDetailOpenApiVO) HasDeviceType() bool`

HasDeviceType returns a boolean if a field has been set.

### GetId

`func (o *FwHistoryInfoDetailOpenApiVO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *FwHistoryInfoDetailOpenApiVO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *FwHistoryInfoDetailOpenApiVO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *FwHistoryInfoDetailOpenApiVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetMixed

`func (o *FwHistoryInfoDetailOpenApiVO) GetMixed() bool`

GetMixed returns the Mixed field if non-nil, zero value otherwise.

### GetMixedOk

`func (o *FwHistoryInfoDetailOpenApiVO) GetMixedOk() (*bool, bool)`

GetMixedOk returns a tuple with the Mixed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMixed

`func (o *FwHistoryInfoDetailOpenApiVO) SetMixed(v bool)`

SetMixed sets Mixed field to given value.

### HasMixed

`func (o *FwHistoryInfoDetailOpenApiVO) HasMixed() bool`

HasMixed returns a boolean if a field has been set.

### GetShowModel

`func (o *FwHistoryInfoDetailOpenApiVO) GetShowModel() string`

GetShowModel returns the ShowModel field if non-nil, zero value otherwise.

### GetShowModelOk

`func (o *FwHistoryInfoDetailOpenApiVO) GetShowModelOk() (*string, bool)`

GetShowModelOk returns a tuple with the ShowModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowModel

`func (o *FwHistoryInfoDetailOpenApiVO) SetShowModel(v string)`

SetShowModel sets ShowModel field to given value.

### HasShowModel

`func (o *FwHistoryInfoDetailOpenApiVO) HasShowModel() bool`

HasShowModel returns a boolean if a field has been set.

### GetVersion

`func (o *FwHistoryInfoDetailOpenApiVO) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *FwHistoryInfoDetailOpenApiVO) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *FwHistoryInfoDetailOpenApiVO) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *FwHistoryInfoDetailOpenApiVO) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetVersionList

`func (o *FwHistoryInfoDetailOpenApiVO) GetVersionList() []FwVersionBriefInfoOpenApiVO`

GetVersionList returns the VersionList field if non-nil, zero value otherwise.

### GetVersionListOk

`func (o *FwHistoryInfoDetailOpenApiVO) GetVersionListOk() (*[]FwVersionBriefInfoOpenApiVO, bool)`

GetVersionListOk returns a tuple with the VersionList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersionList

`func (o *FwHistoryInfoDetailOpenApiVO) SetVersionList(v []FwVersionBriefInfoOpenApiVO)`

SetVersionList sets VersionList field to given value.

### HasVersionList

`func (o *FwHistoryInfoDetailOpenApiVO) HasVersionList() bool`

HasVersionList returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


