# PortSecurityLldpCustomVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LldpAuthId** | Pointer to **int32** | Port Security based on LLDP parameter [lldpAuthId] should be 1-2147483647. | [optional] 
**LldpSubtype** | Pointer to **int32** | Port Security based on LLDP parameter [lldpSubtype] should be 1-4, 6-7, 100-101. 1: chassis component, 2: interface alias, 3: port component, 4: mac address, 6: interface name, 7: local assigned, 100: Network Address For Ipv4, 101: Network Address For Ipv6. Required when lldpType is 3 (chassis ID). | [optional] 
**LldpType** | Pointer to **int32** | Port Security based on LLDP parameter [lldpType] should be 1-3. 1: system name, 2: system description, 3: chassis ID. | [optional] 
**LldpValue** | Pointer to **string** | Port Security based on LLDP parameter [lldpValue] should be 1–255 characters in length and must not contain &#39;?&#39; or &#39;\&quot;&#39;. Required when lldpType is set. When lldpType is 3: lldpSubtype 4 requires a unicast MAC address, 100 requires an IPv4 address, 101 requires an IPv6 address; otherwise 1-255 visible ASCII characters. | [optional] 

## Methods

### NewPortSecurityLldpCustomVO

`func NewPortSecurityLldpCustomVO() *PortSecurityLldpCustomVO`

NewPortSecurityLldpCustomVO instantiates a new PortSecurityLldpCustomVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPortSecurityLldpCustomVOWithDefaults

`func NewPortSecurityLldpCustomVOWithDefaults() *PortSecurityLldpCustomVO`

NewPortSecurityLldpCustomVOWithDefaults instantiates a new PortSecurityLldpCustomVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLldpAuthId

`func (o *PortSecurityLldpCustomVO) GetLldpAuthId() int32`

GetLldpAuthId returns the LldpAuthId field if non-nil, zero value otherwise.

### GetLldpAuthIdOk

`func (o *PortSecurityLldpCustomVO) GetLldpAuthIdOk() (*int32, bool)`

GetLldpAuthIdOk returns a tuple with the LldpAuthId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLldpAuthId

`func (o *PortSecurityLldpCustomVO) SetLldpAuthId(v int32)`

SetLldpAuthId sets LldpAuthId field to given value.

### HasLldpAuthId

`func (o *PortSecurityLldpCustomVO) HasLldpAuthId() bool`

HasLldpAuthId returns a boolean if a field has been set.

### GetLldpSubtype

`func (o *PortSecurityLldpCustomVO) GetLldpSubtype() int32`

GetLldpSubtype returns the LldpSubtype field if non-nil, zero value otherwise.

### GetLldpSubtypeOk

`func (o *PortSecurityLldpCustomVO) GetLldpSubtypeOk() (*int32, bool)`

GetLldpSubtypeOk returns a tuple with the LldpSubtype field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLldpSubtype

`func (o *PortSecurityLldpCustomVO) SetLldpSubtype(v int32)`

SetLldpSubtype sets LldpSubtype field to given value.

### HasLldpSubtype

`func (o *PortSecurityLldpCustomVO) HasLldpSubtype() bool`

HasLldpSubtype returns a boolean if a field has been set.

### GetLldpType

`func (o *PortSecurityLldpCustomVO) GetLldpType() int32`

GetLldpType returns the LldpType field if non-nil, zero value otherwise.

### GetLldpTypeOk

`func (o *PortSecurityLldpCustomVO) GetLldpTypeOk() (*int32, bool)`

GetLldpTypeOk returns a tuple with the LldpType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLldpType

`func (o *PortSecurityLldpCustomVO) SetLldpType(v int32)`

SetLldpType sets LldpType field to given value.

### HasLldpType

`func (o *PortSecurityLldpCustomVO) HasLldpType() bool`

HasLldpType returns a boolean if a field has been set.

### GetLldpValue

`func (o *PortSecurityLldpCustomVO) GetLldpValue() string`

GetLldpValue returns the LldpValue field if non-nil, zero value otherwise.

### GetLldpValueOk

`func (o *PortSecurityLldpCustomVO) GetLldpValueOk() (*string, bool)`

GetLldpValueOk returns a tuple with the LldpValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLldpValue

`func (o *PortSecurityLldpCustomVO) SetLldpValue(v string)`

SetLldpValue sets LldpValue field to given value.

### HasLldpValue

`func (o *PortSecurityLldpCustomVO) HasLldpValue() bool`

HasLldpValue returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


