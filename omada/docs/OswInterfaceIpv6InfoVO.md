# OswInterfaceIpv6InfoVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DnsList** | Pointer to [**[]OswInterfaceV6DnsInfoVO**](OswInterfaceV6DnsInfoVO.md) | IPv6 DNS server list of the interface. | [optional] 
**Ipv6Subnet** | Pointer to **string** | IPv6 address and prefix length of the interface, like 2001:db8::1/64. | [optional] 

## Methods

### NewOswInterfaceIpv6InfoVO

`func NewOswInterfaceIpv6InfoVO() *OswInterfaceIpv6InfoVO`

NewOswInterfaceIpv6InfoVO instantiates a new OswInterfaceIpv6InfoVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOswInterfaceIpv6InfoVOWithDefaults

`func NewOswInterfaceIpv6InfoVOWithDefaults() *OswInterfaceIpv6InfoVO`

NewOswInterfaceIpv6InfoVOWithDefaults instantiates a new OswInterfaceIpv6InfoVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDnsList

`func (o *OswInterfaceIpv6InfoVO) GetDnsList() []OswInterfaceV6DnsInfoVO`

GetDnsList returns the DnsList field if non-nil, zero value otherwise.

### GetDnsListOk

`func (o *OswInterfaceIpv6InfoVO) GetDnsListOk() (*[]OswInterfaceV6DnsInfoVO, bool)`

GetDnsListOk returns a tuple with the DnsList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsList

`func (o *OswInterfaceIpv6InfoVO) SetDnsList(v []OswInterfaceV6DnsInfoVO)`

SetDnsList sets DnsList field to given value.

### HasDnsList

`func (o *OswInterfaceIpv6InfoVO) HasDnsList() bool`

HasDnsList returns a boolean if a field has been set.

### GetIpv6Subnet

`func (o *OswInterfaceIpv6InfoVO) GetIpv6Subnet() string`

GetIpv6Subnet returns the Ipv6Subnet field if non-nil, zero value otherwise.

### GetIpv6SubnetOk

`func (o *OswInterfaceIpv6InfoVO) GetIpv6SubnetOk() (*string, bool)`

GetIpv6SubnetOk returns a tuple with the Ipv6Subnet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv6Subnet

`func (o *OswInterfaceIpv6InfoVO) SetIpv6Subnet(v string)`

SetIpv6Subnet sets Ipv6Subnet field to given value.

### HasIpv6Subnet

`func (o *OswInterfaceIpv6InfoVO) HasIpv6Subnet() bool`

HasIpv6Subnet returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


