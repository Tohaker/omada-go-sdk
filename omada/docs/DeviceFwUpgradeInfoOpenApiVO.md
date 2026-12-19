# DeviceFwUpgradeInfoOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BadStatus** | Pointer to **int32** | Current firmware version bad status, should be a value as follows: should be a value as follows: 0(normal), 1(critical), 2(revoked). | [optional] 
**Beta** | Pointer to [**FwVersionInfoOpenApiVO**](FwVersionInfoOpenApiVO.md) | Available firmware version to update in early access channel. | [optional] 
**CompoundModel** | Pointer to **string** | Device Model with ModelVersion, specified model will contains its 16-bits code. | [optional] 
**CurrentChannel** | Pointer to **int32** | Firmware version release channel, should be a value as follows: 0(Stable), 1(Release Candidate), 2(Early Access) | [optional] 
**CurrentVersion** | Pointer to **string** | Firmware version that some devices currently use. | [optional] 
**DeviceType** | Pointer to **string** | Device type, should be a value as follows: ap, gateway, switch | [optional] 
**Id** | Pointer to **string** | Device Model Identity. | [optional] 
**Mixed** | Pointer to **bool** | Whether there are different firmware versions for the same compound model. If true, all the firmware version should be queried from openapi &#39;Get device detail info of designated compound model&#39; | [optional] 
**Model** | Pointer to **string** | Device Model without model version. | [optional] 
**ModelVersion** | Pointer to **string** | Device Model Version | [optional] 
**Rc** | Pointer to [**FwVersionInfoOpenApiVO**](FwVersionInfoOpenApiVO.md) | Available firmware version to update in release candidate channel. | [optional] 
**ShowModel** | Pointer to **string** | Device Model with ModelVersion, format: {model} vx.y | [optional] 
**Stable** | Pointer to [**FwVersionInfoOpenApiVO**](FwVersionInfoOpenApiVO.md) | Available firmware version to update in stable channel. | [optional] 

## Methods

### NewDeviceFwUpgradeInfoOpenApiVO

`func NewDeviceFwUpgradeInfoOpenApiVO() *DeviceFwUpgradeInfoOpenApiVO`

NewDeviceFwUpgradeInfoOpenApiVO instantiates a new DeviceFwUpgradeInfoOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceFwUpgradeInfoOpenApiVOWithDefaults

`func NewDeviceFwUpgradeInfoOpenApiVOWithDefaults() *DeviceFwUpgradeInfoOpenApiVO`

NewDeviceFwUpgradeInfoOpenApiVOWithDefaults instantiates a new DeviceFwUpgradeInfoOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBadStatus

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetBadStatus() int32`

GetBadStatus returns the BadStatus field if non-nil, zero value otherwise.

### GetBadStatusOk

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetBadStatusOk() (*int32, bool)`

GetBadStatusOk returns a tuple with the BadStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBadStatus

`func (o *DeviceFwUpgradeInfoOpenApiVO) SetBadStatus(v int32)`

SetBadStatus sets BadStatus field to given value.

### HasBadStatus

`func (o *DeviceFwUpgradeInfoOpenApiVO) HasBadStatus() bool`

HasBadStatus returns a boolean if a field has been set.

### GetBeta

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetBeta() FwVersionInfoOpenApiVO`

GetBeta returns the Beta field if non-nil, zero value otherwise.

### GetBetaOk

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetBetaOk() (*FwVersionInfoOpenApiVO, bool)`

GetBetaOk returns a tuple with the Beta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBeta

`func (o *DeviceFwUpgradeInfoOpenApiVO) SetBeta(v FwVersionInfoOpenApiVO)`

SetBeta sets Beta field to given value.

### HasBeta

`func (o *DeviceFwUpgradeInfoOpenApiVO) HasBeta() bool`

HasBeta returns a boolean if a field has been set.

### GetCompoundModel

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetCompoundModel() string`

GetCompoundModel returns the CompoundModel field if non-nil, zero value otherwise.

### GetCompoundModelOk

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetCompoundModelOk() (*string, bool)`

GetCompoundModelOk returns a tuple with the CompoundModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompoundModel

`func (o *DeviceFwUpgradeInfoOpenApiVO) SetCompoundModel(v string)`

SetCompoundModel sets CompoundModel field to given value.

### HasCompoundModel

`func (o *DeviceFwUpgradeInfoOpenApiVO) HasCompoundModel() bool`

HasCompoundModel returns a boolean if a field has been set.

### GetCurrentChannel

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetCurrentChannel() int32`

GetCurrentChannel returns the CurrentChannel field if non-nil, zero value otherwise.

### GetCurrentChannelOk

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetCurrentChannelOk() (*int32, bool)`

GetCurrentChannelOk returns a tuple with the CurrentChannel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentChannel

`func (o *DeviceFwUpgradeInfoOpenApiVO) SetCurrentChannel(v int32)`

SetCurrentChannel sets CurrentChannel field to given value.

### HasCurrentChannel

`func (o *DeviceFwUpgradeInfoOpenApiVO) HasCurrentChannel() bool`

HasCurrentChannel returns a boolean if a field has been set.

### GetCurrentVersion

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetCurrentVersion() string`

GetCurrentVersion returns the CurrentVersion field if non-nil, zero value otherwise.

### GetCurrentVersionOk

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetCurrentVersionOk() (*string, bool)`

GetCurrentVersionOk returns a tuple with the CurrentVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentVersion

`func (o *DeviceFwUpgradeInfoOpenApiVO) SetCurrentVersion(v string)`

SetCurrentVersion sets CurrentVersion field to given value.

### HasCurrentVersion

`func (o *DeviceFwUpgradeInfoOpenApiVO) HasCurrentVersion() bool`

HasCurrentVersion returns a boolean if a field has been set.

### GetDeviceType

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetDeviceType() string`

GetDeviceType returns the DeviceType field if non-nil, zero value otherwise.

### GetDeviceTypeOk

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetDeviceTypeOk() (*string, bool)`

GetDeviceTypeOk returns a tuple with the DeviceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceType

`func (o *DeviceFwUpgradeInfoOpenApiVO) SetDeviceType(v string)`

SetDeviceType sets DeviceType field to given value.

### HasDeviceType

`func (o *DeviceFwUpgradeInfoOpenApiVO) HasDeviceType() bool`

HasDeviceType returns a boolean if a field has been set.

### GetId

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DeviceFwUpgradeInfoOpenApiVO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *DeviceFwUpgradeInfoOpenApiVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetMixed

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetMixed() bool`

GetMixed returns the Mixed field if non-nil, zero value otherwise.

### GetMixedOk

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetMixedOk() (*bool, bool)`

GetMixedOk returns a tuple with the Mixed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMixed

`func (o *DeviceFwUpgradeInfoOpenApiVO) SetMixed(v bool)`

SetMixed sets Mixed field to given value.

### HasMixed

`func (o *DeviceFwUpgradeInfoOpenApiVO) HasMixed() bool`

HasMixed returns a boolean if a field has been set.

### GetModel

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *DeviceFwUpgradeInfoOpenApiVO) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *DeviceFwUpgradeInfoOpenApiVO) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetModelVersion

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetModelVersion() string`

GetModelVersion returns the ModelVersion field if non-nil, zero value otherwise.

### GetModelVersionOk

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetModelVersionOk() (*string, bool)`

GetModelVersionOk returns a tuple with the ModelVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelVersion

`func (o *DeviceFwUpgradeInfoOpenApiVO) SetModelVersion(v string)`

SetModelVersion sets ModelVersion field to given value.

### HasModelVersion

`func (o *DeviceFwUpgradeInfoOpenApiVO) HasModelVersion() bool`

HasModelVersion returns a boolean if a field has been set.

### GetRc

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetRc() FwVersionInfoOpenApiVO`

GetRc returns the Rc field if non-nil, zero value otherwise.

### GetRcOk

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetRcOk() (*FwVersionInfoOpenApiVO, bool)`

GetRcOk returns a tuple with the Rc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRc

`func (o *DeviceFwUpgradeInfoOpenApiVO) SetRc(v FwVersionInfoOpenApiVO)`

SetRc sets Rc field to given value.

### HasRc

`func (o *DeviceFwUpgradeInfoOpenApiVO) HasRc() bool`

HasRc returns a boolean if a field has been set.

### GetShowModel

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetShowModel() string`

GetShowModel returns the ShowModel field if non-nil, zero value otherwise.

### GetShowModelOk

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetShowModelOk() (*string, bool)`

GetShowModelOk returns a tuple with the ShowModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowModel

`func (o *DeviceFwUpgradeInfoOpenApiVO) SetShowModel(v string)`

SetShowModel sets ShowModel field to given value.

### HasShowModel

`func (o *DeviceFwUpgradeInfoOpenApiVO) HasShowModel() bool`

HasShowModel returns a boolean if a field has been set.

### GetStable

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetStable() FwVersionInfoOpenApiVO`

GetStable returns the Stable field if non-nil, zero value otherwise.

### GetStableOk

`func (o *DeviceFwUpgradeInfoOpenApiVO) GetStableOk() (*FwVersionInfoOpenApiVO, bool)`

GetStableOk returns a tuple with the Stable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStable

`func (o *DeviceFwUpgradeInfoOpenApiVO) SetStable(v FwVersionInfoOpenApiVO)`

SetStable sets Stable field to given value.

### HasStable

`func (o *DeviceFwUpgradeInfoOpenApiVO) HasStable() bool`

HasStable returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


