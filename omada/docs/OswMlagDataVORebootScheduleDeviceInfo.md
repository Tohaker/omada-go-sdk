# OswMlagDataVORebootScheduleDeviceInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Member** | Pointer to [**[]RebootScheduleDeviceInfo**](RebootScheduleDeviceInfo.md) | Devices that belong to the MLAG group. | [optional] 
**MlagId** | Pointer to **string** | Identifier of the MLAG group. | [optional] 
**MlagMembers** | Pointer to [**[]OswMlagMemberPortVO**](OswMlagMemberPortVO.md) | Member ports that make up the MLAG group. | [optional] 
**MlagName** | Pointer to **string** | Name of the MLAG group. | [optional] 
**MlagStatus** | Pointer to **int32** | Status code of the MLAG group. | [optional] 

## Methods

### NewOswMlagDataVORebootScheduleDeviceInfo

`func NewOswMlagDataVORebootScheduleDeviceInfo() *OswMlagDataVORebootScheduleDeviceInfo`

NewOswMlagDataVORebootScheduleDeviceInfo instantiates a new OswMlagDataVORebootScheduleDeviceInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOswMlagDataVORebootScheduleDeviceInfoWithDefaults

`func NewOswMlagDataVORebootScheduleDeviceInfoWithDefaults() *OswMlagDataVORebootScheduleDeviceInfo`

NewOswMlagDataVORebootScheduleDeviceInfoWithDefaults instantiates a new OswMlagDataVORebootScheduleDeviceInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMember

`func (o *OswMlagDataVORebootScheduleDeviceInfo) GetMember() []RebootScheduleDeviceInfo`

GetMember returns the Member field if non-nil, zero value otherwise.

### GetMemberOk

`func (o *OswMlagDataVORebootScheduleDeviceInfo) GetMemberOk() (*[]RebootScheduleDeviceInfo, bool)`

GetMemberOk returns a tuple with the Member field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMember

`func (o *OswMlagDataVORebootScheduleDeviceInfo) SetMember(v []RebootScheduleDeviceInfo)`

SetMember sets Member field to given value.

### HasMember

`func (o *OswMlagDataVORebootScheduleDeviceInfo) HasMember() bool`

HasMember returns a boolean if a field has been set.

### GetMlagId

`func (o *OswMlagDataVORebootScheduleDeviceInfo) GetMlagId() string`

GetMlagId returns the MlagId field if non-nil, zero value otherwise.

### GetMlagIdOk

`func (o *OswMlagDataVORebootScheduleDeviceInfo) GetMlagIdOk() (*string, bool)`

GetMlagIdOk returns a tuple with the MlagId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMlagId

`func (o *OswMlagDataVORebootScheduleDeviceInfo) SetMlagId(v string)`

SetMlagId sets MlagId field to given value.

### HasMlagId

`func (o *OswMlagDataVORebootScheduleDeviceInfo) HasMlagId() bool`

HasMlagId returns a boolean if a field has been set.

### GetMlagMembers

`func (o *OswMlagDataVORebootScheduleDeviceInfo) GetMlagMembers() []OswMlagMemberPortVO`

GetMlagMembers returns the MlagMembers field if non-nil, zero value otherwise.

### GetMlagMembersOk

`func (o *OswMlagDataVORebootScheduleDeviceInfo) GetMlagMembersOk() (*[]OswMlagMemberPortVO, bool)`

GetMlagMembersOk returns a tuple with the MlagMembers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMlagMembers

`func (o *OswMlagDataVORebootScheduleDeviceInfo) SetMlagMembers(v []OswMlagMemberPortVO)`

SetMlagMembers sets MlagMembers field to given value.

### HasMlagMembers

`func (o *OswMlagDataVORebootScheduleDeviceInfo) HasMlagMembers() bool`

HasMlagMembers returns a boolean if a field has been set.

### GetMlagName

`func (o *OswMlagDataVORebootScheduleDeviceInfo) GetMlagName() string`

GetMlagName returns the MlagName field if non-nil, zero value otherwise.

### GetMlagNameOk

`func (o *OswMlagDataVORebootScheduleDeviceInfo) GetMlagNameOk() (*string, bool)`

GetMlagNameOk returns a tuple with the MlagName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMlagName

`func (o *OswMlagDataVORebootScheduleDeviceInfo) SetMlagName(v string)`

SetMlagName sets MlagName field to given value.

### HasMlagName

`func (o *OswMlagDataVORebootScheduleDeviceInfo) HasMlagName() bool`

HasMlagName returns a boolean if a field has been set.

### GetMlagStatus

`func (o *OswMlagDataVORebootScheduleDeviceInfo) GetMlagStatus() int32`

GetMlagStatus returns the MlagStatus field if non-nil, zero value otherwise.

### GetMlagStatusOk

`func (o *OswMlagDataVORebootScheduleDeviceInfo) GetMlagStatusOk() (*int32, bool)`

GetMlagStatusOk returns a tuple with the MlagStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMlagStatus

`func (o *OswMlagDataVORebootScheduleDeviceInfo) SetMlagStatus(v int32)`

SetMlagStatus sets MlagStatus field to given value.

### HasMlagStatus

`func (o *OswMlagDataVORebootScheduleDeviceInfo) HasMlagStatus() bool`

HasMlagStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


