# ApPortVlanCustomSettingOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AddVlanMode** | Pointer to **int32** | Add VLAN mode. 0: By Network; 1: By VLAN ID. | [optional] 
**NativeVlanId** | Pointer to **int32** | Native VLAN ID when parameter [addVlanMode] is 1. | [optional] 
**NetworkId** | Pointer to **string** | Network ID when parameter [addVlanMode] is 0. For a multi-VLAN network, the value may contain the VLAN ID suffix. | [optional] 
**TaggedNetworkIds** | Pointer to **[]string** | Network IDs selected for tagged VLAN configuration when parameter [addVlanMode] is 0. | [optional] 
**TaggedVlanIds** | Pointer to **string** | Manually configured tagged VLAN ID list when parameter [addVlanMode] is 1. The value may contain comma-separated VLAN IDs or ranges. | [optional] 
**UntaggedNetworkIds** | Pointer to **[]string** | Network IDs selected for untagged VLAN configuration when parameter [addVlanMode] is 0. | [optional] 
**UntaggedVlanIds** | Pointer to **string** | Manually configured untagged VLAN ID list when parameter [addVlanMode] is 1. The value may contain comma-separated VLAN IDs or ranges. | [optional] 

## Methods

### NewApPortVlanCustomSettingOpenApiVO

`func NewApPortVlanCustomSettingOpenApiVO() *ApPortVlanCustomSettingOpenApiVO`

NewApPortVlanCustomSettingOpenApiVO instantiates a new ApPortVlanCustomSettingOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApPortVlanCustomSettingOpenApiVOWithDefaults

`func NewApPortVlanCustomSettingOpenApiVOWithDefaults() *ApPortVlanCustomSettingOpenApiVO`

NewApPortVlanCustomSettingOpenApiVOWithDefaults instantiates a new ApPortVlanCustomSettingOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAddVlanMode

`func (o *ApPortVlanCustomSettingOpenApiVO) GetAddVlanMode() int32`

GetAddVlanMode returns the AddVlanMode field if non-nil, zero value otherwise.

### GetAddVlanModeOk

`func (o *ApPortVlanCustomSettingOpenApiVO) GetAddVlanModeOk() (*int32, bool)`

GetAddVlanModeOk returns a tuple with the AddVlanMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddVlanMode

`func (o *ApPortVlanCustomSettingOpenApiVO) SetAddVlanMode(v int32)`

SetAddVlanMode sets AddVlanMode field to given value.

### HasAddVlanMode

`func (o *ApPortVlanCustomSettingOpenApiVO) HasAddVlanMode() bool`

HasAddVlanMode returns a boolean if a field has been set.

### GetNativeVlanId

`func (o *ApPortVlanCustomSettingOpenApiVO) GetNativeVlanId() int32`

GetNativeVlanId returns the NativeVlanId field if non-nil, zero value otherwise.

### GetNativeVlanIdOk

`func (o *ApPortVlanCustomSettingOpenApiVO) GetNativeVlanIdOk() (*int32, bool)`

GetNativeVlanIdOk returns a tuple with the NativeVlanId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNativeVlanId

`func (o *ApPortVlanCustomSettingOpenApiVO) SetNativeVlanId(v int32)`

SetNativeVlanId sets NativeVlanId field to given value.

### HasNativeVlanId

`func (o *ApPortVlanCustomSettingOpenApiVO) HasNativeVlanId() bool`

HasNativeVlanId returns a boolean if a field has been set.

### GetNetworkId

`func (o *ApPortVlanCustomSettingOpenApiVO) GetNetworkId() string`

GetNetworkId returns the NetworkId field if non-nil, zero value otherwise.

### GetNetworkIdOk

`func (o *ApPortVlanCustomSettingOpenApiVO) GetNetworkIdOk() (*string, bool)`

GetNetworkIdOk returns a tuple with the NetworkId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkId

`func (o *ApPortVlanCustomSettingOpenApiVO) SetNetworkId(v string)`

SetNetworkId sets NetworkId field to given value.

### HasNetworkId

`func (o *ApPortVlanCustomSettingOpenApiVO) HasNetworkId() bool`

HasNetworkId returns a boolean if a field has been set.

### GetTaggedNetworkIds

`func (o *ApPortVlanCustomSettingOpenApiVO) GetTaggedNetworkIds() []string`

GetTaggedNetworkIds returns the TaggedNetworkIds field if non-nil, zero value otherwise.

### GetTaggedNetworkIdsOk

`func (o *ApPortVlanCustomSettingOpenApiVO) GetTaggedNetworkIdsOk() (*[]string, bool)`

GetTaggedNetworkIdsOk returns a tuple with the TaggedNetworkIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaggedNetworkIds

`func (o *ApPortVlanCustomSettingOpenApiVO) SetTaggedNetworkIds(v []string)`

SetTaggedNetworkIds sets TaggedNetworkIds field to given value.

### HasTaggedNetworkIds

`func (o *ApPortVlanCustomSettingOpenApiVO) HasTaggedNetworkIds() bool`

HasTaggedNetworkIds returns a boolean if a field has been set.

### GetTaggedVlanIds

`func (o *ApPortVlanCustomSettingOpenApiVO) GetTaggedVlanIds() string`

GetTaggedVlanIds returns the TaggedVlanIds field if non-nil, zero value otherwise.

### GetTaggedVlanIdsOk

`func (o *ApPortVlanCustomSettingOpenApiVO) GetTaggedVlanIdsOk() (*string, bool)`

GetTaggedVlanIdsOk returns a tuple with the TaggedVlanIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaggedVlanIds

`func (o *ApPortVlanCustomSettingOpenApiVO) SetTaggedVlanIds(v string)`

SetTaggedVlanIds sets TaggedVlanIds field to given value.

### HasTaggedVlanIds

`func (o *ApPortVlanCustomSettingOpenApiVO) HasTaggedVlanIds() bool`

HasTaggedVlanIds returns a boolean if a field has been set.

### GetUntaggedNetworkIds

`func (o *ApPortVlanCustomSettingOpenApiVO) GetUntaggedNetworkIds() []string`

GetUntaggedNetworkIds returns the UntaggedNetworkIds field if non-nil, zero value otherwise.

### GetUntaggedNetworkIdsOk

`func (o *ApPortVlanCustomSettingOpenApiVO) GetUntaggedNetworkIdsOk() (*[]string, bool)`

GetUntaggedNetworkIdsOk returns a tuple with the UntaggedNetworkIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUntaggedNetworkIds

`func (o *ApPortVlanCustomSettingOpenApiVO) SetUntaggedNetworkIds(v []string)`

SetUntaggedNetworkIds sets UntaggedNetworkIds field to given value.

### HasUntaggedNetworkIds

`func (o *ApPortVlanCustomSettingOpenApiVO) HasUntaggedNetworkIds() bool`

HasUntaggedNetworkIds returns a boolean if a field has been set.

### GetUntaggedVlanIds

`func (o *ApPortVlanCustomSettingOpenApiVO) GetUntaggedVlanIds() string`

GetUntaggedVlanIds returns the UntaggedVlanIds field if non-nil, zero value otherwise.

### GetUntaggedVlanIdsOk

`func (o *ApPortVlanCustomSettingOpenApiVO) GetUntaggedVlanIdsOk() (*string, bool)`

GetUntaggedVlanIdsOk returns a tuple with the UntaggedVlanIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUntaggedVlanIds

`func (o *ApPortVlanCustomSettingOpenApiVO) SetUntaggedVlanIds(v string)`

SetUntaggedVlanIds sets UntaggedVlanIds field to given value.

### HasUntaggedVlanIds

`func (o *ApPortVlanCustomSettingOpenApiVO) HasUntaggedVlanIds() bool`

HasUntaggedVlanIds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


