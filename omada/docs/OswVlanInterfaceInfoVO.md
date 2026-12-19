# OswVlanInterfaceInfoVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Ipv4** | Pointer to [**OswInterfaceIpv4InfoVO**](OswInterfaceIpv4InfoVO.md) | IPv4 information. | [optional] 
**Ipv4Mode** | Pointer to **int32** | IPv4 mode. 0: DHCP, 1: Static. | [optional] 
**Mac** | Pointer to **string** | MAC address. | [optional] 
**StackId** | Pointer to **string** | Stack ID. | [optional] 

## Methods

### NewOswVlanInterfaceInfoVO

`func NewOswVlanInterfaceInfoVO() *OswVlanInterfaceInfoVO`

NewOswVlanInterfaceInfoVO instantiates a new OswVlanInterfaceInfoVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOswVlanInterfaceInfoVOWithDefaults

`func NewOswVlanInterfaceInfoVOWithDefaults() *OswVlanInterfaceInfoVO`

NewOswVlanInterfaceInfoVOWithDefaults instantiates a new OswVlanInterfaceInfoVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIpv4

`func (o *OswVlanInterfaceInfoVO) GetIpv4() OswInterfaceIpv4InfoVO`

GetIpv4 returns the Ipv4 field if non-nil, zero value otherwise.

### GetIpv4Ok

`func (o *OswVlanInterfaceInfoVO) GetIpv4Ok() (*OswInterfaceIpv4InfoVO, bool)`

GetIpv4Ok returns a tuple with the Ipv4 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv4

`func (o *OswVlanInterfaceInfoVO) SetIpv4(v OswInterfaceIpv4InfoVO)`

SetIpv4 sets Ipv4 field to given value.

### HasIpv4

`func (o *OswVlanInterfaceInfoVO) HasIpv4() bool`

HasIpv4 returns a boolean if a field has been set.

### GetIpv4Mode

`func (o *OswVlanInterfaceInfoVO) GetIpv4Mode() int32`

GetIpv4Mode returns the Ipv4Mode field if non-nil, zero value otherwise.

### GetIpv4ModeOk

`func (o *OswVlanInterfaceInfoVO) GetIpv4ModeOk() (*int32, bool)`

GetIpv4ModeOk returns a tuple with the Ipv4Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv4Mode

`func (o *OswVlanInterfaceInfoVO) SetIpv4Mode(v int32)`

SetIpv4Mode sets Ipv4Mode field to given value.

### HasIpv4Mode

`func (o *OswVlanInterfaceInfoVO) HasIpv4Mode() bool`

HasIpv4Mode returns a boolean if a field has been set.

### GetMac

`func (o *OswVlanInterfaceInfoVO) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *OswVlanInterfaceInfoVO) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *OswVlanInterfaceInfoVO) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *OswVlanInterfaceInfoVO) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetStackId

`func (o *OswVlanInterfaceInfoVO) GetStackId() string`

GetStackId returns the StackId field if non-nil, zero value otherwise.

### GetStackIdOk

`func (o *OswVlanInterfaceInfoVO) GetStackIdOk() (*string, bool)`

GetStackIdOk returns a tuple with the StackId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStackId

`func (o *OswVlanInterfaceInfoVO) SetStackId(v string)`

SetStackId sets StackId field to given value.

### HasStackId

`func (o *OswVlanInterfaceInfoVO) HasStackId() bool`

HasStackId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


