# OswInterfaceV6DnsInfoVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Dns** | Pointer to **string** | IPv6 DNS server address, like 2001:4860:4860::8888. | [optional] 
**Primary** | Pointer to **int32** | Whether this DNS server is primary. | [optional] 

## Methods

### NewOswInterfaceV6DnsInfoVO

`func NewOswInterfaceV6DnsInfoVO() *OswInterfaceV6DnsInfoVO`

NewOswInterfaceV6DnsInfoVO instantiates a new OswInterfaceV6DnsInfoVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOswInterfaceV6DnsInfoVOWithDefaults

`func NewOswInterfaceV6DnsInfoVOWithDefaults() *OswInterfaceV6DnsInfoVO`

NewOswInterfaceV6DnsInfoVOWithDefaults instantiates a new OswInterfaceV6DnsInfoVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDns

`func (o *OswInterfaceV6DnsInfoVO) GetDns() string`

GetDns returns the Dns field if non-nil, zero value otherwise.

### GetDnsOk

`func (o *OswInterfaceV6DnsInfoVO) GetDnsOk() (*string, bool)`

GetDnsOk returns a tuple with the Dns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDns

`func (o *OswInterfaceV6DnsInfoVO) SetDns(v string)`

SetDns sets Dns field to given value.

### HasDns

`func (o *OswInterfaceV6DnsInfoVO) HasDns() bool`

HasDns returns a boolean if a field has been set.

### GetPrimary

`func (o *OswInterfaceV6DnsInfoVO) GetPrimary() int32`

GetPrimary returns the Primary field if non-nil, zero value otherwise.

### GetPrimaryOk

`func (o *OswInterfaceV6DnsInfoVO) GetPrimaryOk() (*int32, bool)`

GetPrimaryOk returns a tuple with the Primary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrimary

`func (o *OswInterfaceV6DnsInfoVO) SetPrimary(v int32)`

SetPrimary sets Primary field to given value.

### HasPrimary

`func (o *OswInterfaceV6DnsInfoVO) HasPrimary() bool`

HasPrimary returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


