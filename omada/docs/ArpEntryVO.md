# ArpEntryVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Interface** | Pointer to **string** | Interface name associated with the ARP entry. | [optional] 
**Ip** | Pointer to **string** | ARP entry IP address. | [optional] 
**Mac** | Pointer to **string** | ARP entry MAC address. | [optional] 
**Type** | Pointer to **int32** | ARP entry type. | [optional] 

## Methods

### NewArpEntryVO

`func NewArpEntryVO() *ArpEntryVO`

NewArpEntryVO instantiates a new ArpEntryVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewArpEntryVOWithDefaults

`func NewArpEntryVOWithDefaults() *ArpEntryVO`

NewArpEntryVOWithDefaults instantiates a new ArpEntryVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInterface

`func (o *ArpEntryVO) GetInterface() string`

GetInterface returns the Interface field if non-nil, zero value otherwise.

### GetInterfaceOk

`func (o *ArpEntryVO) GetInterfaceOk() (*string, bool)`

GetInterfaceOk returns a tuple with the Interface field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterface

`func (o *ArpEntryVO) SetInterface(v string)`

SetInterface sets Interface field to given value.

### HasInterface

`func (o *ArpEntryVO) HasInterface() bool`

HasInterface returns a boolean if a field has been set.

### GetIp

`func (o *ArpEntryVO) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *ArpEntryVO) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *ArpEntryVO) SetIp(v string)`

SetIp sets Ip field to given value.

### HasIp

`func (o *ArpEntryVO) HasIp() bool`

HasIp returns a boolean if a field has been set.

### GetMac

`func (o *ArpEntryVO) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *ArpEntryVO) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *ArpEntryVO) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *ArpEntryVO) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetType

`func (o *ArpEntryVO) GetType() int32`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ArpEntryVO) GetTypeOk() (*int32, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ArpEntryVO) SetType(v int32)`

SetType sets Type field to given value.

### HasType

`func (o *ArpEntryVO) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


