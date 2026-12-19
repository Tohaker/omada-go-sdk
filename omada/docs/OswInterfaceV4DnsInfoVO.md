# OswInterfaceV4DnsInfoVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Dns** | Pointer to **string** | IPv4 DNS server address, like 8.8.8.8. | [optional] 
**Primary** | Pointer to **int32** | Whether this DNS server is primary. | [optional] 

## Methods

### NewOswInterfaceV4DnsInfoVO

`func NewOswInterfaceV4DnsInfoVO() *OswInterfaceV4DnsInfoVO`

NewOswInterfaceV4DnsInfoVO instantiates a new OswInterfaceV4DnsInfoVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOswInterfaceV4DnsInfoVOWithDefaults

`func NewOswInterfaceV4DnsInfoVOWithDefaults() *OswInterfaceV4DnsInfoVO`

NewOswInterfaceV4DnsInfoVOWithDefaults instantiates a new OswInterfaceV4DnsInfoVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDns

`func (o *OswInterfaceV4DnsInfoVO) GetDns() string`

GetDns returns the Dns field if non-nil, zero value otherwise.

### GetDnsOk

`func (o *OswInterfaceV4DnsInfoVO) GetDnsOk() (*string, bool)`

GetDnsOk returns a tuple with the Dns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDns

`func (o *OswInterfaceV4DnsInfoVO) SetDns(v string)`

SetDns sets Dns field to given value.

### HasDns

`func (o *OswInterfaceV4DnsInfoVO) HasDns() bool`

HasDns returns a boolean if a field has been set.

### GetPrimary

`func (o *OswInterfaceV4DnsInfoVO) GetPrimary() int32`

GetPrimary returns the Primary field if non-nil, zero value otherwise.

### GetPrimaryOk

`func (o *OswInterfaceV4DnsInfoVO) GetPrimaryOk() (*int32, bool)`

GetPrimaryOk returns a tuple with the Primary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrimary

`func (o *OswInterfaceV4DnsInfoVO) SetPrimary(v int32)`

SetPrimary sets Primary field to given value.

### HasPrimary

`func (o *OswInterfaceV4DnsInfoVO) HasPrimary() bool`

HasPrimary returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


