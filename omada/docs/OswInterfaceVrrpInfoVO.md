# OswInterfaceVrrpInfoVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**StateV4** | Pointer to **int32** | IPv4 VRRP state. 0: Master, 1: Backup. | [optional] 
**VirtualIpv4List** | Pointer to **[]string** | List of virtual IPv4 addresses in the VRRP group. | [optional] 
**VrrpId** | Pointer to **int32** | VRRP group ID. | [optional] 
**VrrpName** | Pointer to **string** | VRRP group name. | [optional] 

## Methods

### NewOswInterfaceVrrpInfoVO

`func NewOswInterfaceVrrpInfoVO() *OswInterfaceVrrpInfoVO`

NewOswInterfaceVrrpInfoVO instantiates a new OswInterfaceVrrpInfoVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOswInterfaceVrrpInfoVOWithDefaults

`func NewOswInterfaceVrrpInfoVOWithDefaults() *OswInterfaceVrrpInfoVO`

NewOswInterfaceVrrpInfoVOWithDefaults instantiates a new OswInterfaceVrrpInfoVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStateV4

`func (o *OswInterfaceVrrpInfoVO) GetStateV4() int32`

GetStateV4 returns the StateV4 field if non-nil, zero value otherwise.

### GetStateV4Ok

`func (o *OswInterfaceVrrpInfoVO) GetStateV4Ok() (*int32, bool)`

GetStateV4Ok returns a tuple with the StateV4 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStateV4

`func (o *OswInterfaceVrrpInfoVO) SetStateV4(v int32)`

SetStateV4 sets StateV4 field to given value.

### HasStateV4

`func (o *OswInterfaceVrrpInfoVO) HasStateV4() bool`

HasStateV4 returns a boolean if a field has been set.

### GetVirtualIpv4List

`func (o *OswInterfaceVrrpInfoVO) GetVirtualIpv4List() []string`

GetVirtualIpv4List returns the VirtualIpv4List field if non-nil, zero value otherwise.

### GetVirtualIpv4ListOk

`func (o *OswInterfaceVrrpInfoVO) GetVirtualIpv4ListOk() (*[]string, bool)`

GetVirtualIpv4ListOk returns a tuple with the VirtualIpv4List field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVirtualIpv4List

`func (o *OswInterfaceVrrpInfoVO) SetVirtualIpv4List(v []string)`

SetVirtualIpv4List sets VirtualIpv4List field to given value.

### HasVirtualIpv4List

`func (o *OswInterfaceVrrpInfoVO) HasVirtualIpv4List() bool`

HasVirtualIpv4List returns a boolean if a field has been set.

### GetVrrpId

`func (o *OswInterfaceVrrpInfoVO) GetVrrpId() int32`

GetVrrpId returns the VrrpId field if non-nil, zero value otherwise.

### GetVrrpIdOk

`func (o *OswInterfaceVrrpInfoVO) GetVrrpIdOk() (*int32, bool)`

GetVrrpIdOk returns a tuple with the VrrpId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVrrpId

`func (o *OswInterfaceVrrpInfoVO) SetVrrpId(v int32)`

SetVrrpId sets VrrpId field to given value.

### HasVrrpId

`func (o *OswInterfaceVrrpInfoVO) HasVrrpId() bool`

HasVrrpId returns a boolean if a field has been set.

### GetVrrpName

`func (o *OswInterfaceVrrpInfoVO) GetVrrpName() string`

GetVrrpName returns the VrrpName field if non-nil, zero value otherwise.

### GetVrrpNameOk

`func (o *OswInterfaceVrrpInfoVO) GetVrrpNameOk() (*string, bool)`

GetVrrpNameOk returns a tuple with the VrrpName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVrrpName

`func (o *OswInterfaceVrrpInfoVO) SetVrrpName(v string)`

SetVrrpName sets VrrpName field to given value.

### HasVrrpName

`func (o *OswInterfaceVrrpInfoVO) HasVrrpName() bool`

HasVrrpName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


