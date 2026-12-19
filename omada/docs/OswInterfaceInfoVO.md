# OswInterfaceInfoVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Ipv4** | Pointer to [**OswInterfaceIpv4InfoVO**](OswInterfaceIpv4InfoVO.md) | IPv4 runtime information of the interface. | [optional] 
**Ipv4Mode** | Pointer to **int32** | IPv4 address assignment mode of the interface. 0: static, 1: DHCP. | [optional] 
**Ipv6** | Pointer to [**OswInterfaceIpv6InfoVO**](OswInterfaceIpv6InfoVO.md) | IPv6 runtime information of the interface. | [optional] 
**Ipv6Mode** | Pointer to **int32** | IPv6 address assignment mode of the interface. 0: static, 1: dynamic. | [optional] 
**Ospf** | Pointer to [**OswInterfaceOspfInfoVO**](OswInterfaceOspfInfoVO.md) | OSPF runtime information of the interface. | [optional] 
**Status** | Pointer to **int32** | Interface status. 0: down, 1: up. | [optional] 
**Vrrp** | Pointer to [**[]OswInterfaceVrrpInfoVO**](OswInterfaceVrrpInfoVO.md) | VRRP runtime information list of the interface. | [optional] 

## Methods

### NewOswInterfaceInfoVO

`func NewOswInterfaceInfoVO() *OswInterfaceInfoVO`

NewOswInterfaceInfoVO instantiates a new OswInterfaceInfoVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOswInterfaceInfoVOWithDefaults

`func NewOswInterfaceInfoVOWithDefaults() *OswInterfaceInfoVO`

NewOswInterfaceInfoVOWithDefaults instantiates a new OswInterfaceInfoVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIpv4

`func (o *OswInterfaceInfoVO) GetIpv4() OswInterfaceIpv4InfoVO`

GetIpv4 returns the Ipv4 field if non-nil, zero value otherwise.

### GetIpv4Ok

`func (o *OswInterfaceInfoVO) GetIpv4Ok() (*OswInterfaceIpv4InfoVO, bool)`

GetIpv4Ok returns a tuple with the Ipv4 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv4

`func (o *OswInterfaceInfoVO) SetIpv4(v OswInterfaceIpv4InfoVO)`

SetIpv4 sets Ipv4 field to given value.

### HasIpv4

`func (o *OswInterfaceInfoVO) HasIpv4() bool`

HasIpv4 returns a boolean if a field has been set.

### GetIpv4Mode

`func (o *OswInterfaceInfoVO) GetIpv4Mode() int32`

GetIpv4Mode returns the Ipv4Mode field if non-nil, zero value otherwise.

### GetIpv4ModeOk

`func (o *OswInterfaceInfoVO) GetIpv4ModeOk() (*int32, bool)`

GetIpv4ModeOk returns a tuple with the Ipv4Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv4Mode

`func (o *OswInterfaceInfoVO) SetIpv4Mode(v int32)`

SetIpv4Mode sets Ipv4Mode field to given value.

### HasIpv4Mode

`func (o *OswInterfaceInfoVO) HasIpv4Mode() bool`

HasIpv4Mode returns a boolean if a field has been set.

### GetIpv6

`func (o *OswInterfaceInfoVO) GetIpv6() OswInterfaceIpv6InfoVO`

GetIpv6 returns the Ipv6 field if non-nil, zero value otherwise.

### GetIpv6Ok

`func (o *OswInterfaceInfoVO) GetIpv6Ok() (*OswInterfaceIpv6InfoVO, bool)`

GetIpv6Ok returns a tuple with the Ipv6 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv6

`func (o *OswInterfaceInfoVO) SetIpv6(v OswInterfaceIpv6InfoVO)`

SetIpv6 sets Ipv6 field to given value.

### HasIpv6

`func (o *OswInterfaceInfoVO) HasIpv6() bool`

HasIpv6 returns a boolean if a field has been set.

### GetIpv6Mode

`func (o *OswInterfaceInfoVO) GetIpv6Mode() int32`

GetIpv6Mode returns the Ipv6Mode field if non-nil, zero value otherwise.

### GetIpv6ModeOk

`func (o *OswInterfaceInfoVO) GetIpv6ModeOk() (*int32, bool)`

GetIpv6ModeOk returns a tuple with the Ipv6Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv6Mode

`func (o *OswInterfaceInfoVO) SetIpv6Mode(v int32)`

SetIpv6Mode sets Ipv6Mode field to given value.

### HasIpv6Mode

`func (o *OswInterfaceInfoVO) HasIpv6Mode() bool`

HasIpv6Mode returns a boolean if a field has been set.

### GetOspf

`func (o *OswInterfaceInfoVO) GetOspf() OswInterfaceOspfInfoVO`

GetOspf returns the Ospf field if non-nil, zero value otherwise.

### GetOspfOk

`func (o *OswInterfaceInfoVO) GetOspfOk() (*OswInterfaceOspfInfoVO, bool)`

GetOspfOk returns a tuple with the Ospf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOspf

`func (o *OswInterfaceInfoVO) SetOspf(v OswInterfaceOspfInfoVO)`

SetOspf sets Ospf field to given value.

### HasOspf

`func (o *OswInterfaceInfoVO) HasOspf() bool`

HasOspf returns a boolean if a field has been set.

### GetStatus

`func (o *OswInterfaceInfoVO) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *OswInterfaceInfoVO) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *OswInterfaceInfoVO) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *OswInterfaceInfoVO) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetVrrp

`func (o *OswInterfaceInfoVO) GetVrrp() []OswInterfaceVrrpInfoVO`

GetVrrp returns the Vrrp field if non-nil, zero value otherwise.

### GetVrrpOk

`func (o *OswInterfaceInfoVO) GetVrrpOk() (*[]OswInterfaceVrrpInfoVO, bool)`

GetVrrpOk returns a tuple with the Vrrp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVrrp

`func (o *OswInterfaceInfoVO) SetVrrp(v []OswInterfaceVrrpInfoVO)`

SetVrrp sets Vrrp field to given value.

### HasVrrp

`func (o *OswInterfaceInfoVO) HasVrrp() bool`

HasVrrp returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


