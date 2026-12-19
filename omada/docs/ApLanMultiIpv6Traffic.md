# ApLanMultiIpv6Traffic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DhcpV6** | Pointer to **int64** | DHCPv6 packets. | [optional] 
**Mdns** | Pointer to **int64** | Multicast Domain Name System (mDNS) packets. | [optional] 
**Mld** | Pointer to **int64** | IPv6 Multicast Listener Discovery (MLD) packets. | [optional] 
**NsNa** | Pointer to **int64** | IPv6 Neighbor Solicitation (NS) and Neighbor Advertisement (NA) packets. | [optional] 
**Redirect** | Pointer to **int64** | IPv6 ICMP Redirect messages. | [optional] 
**RsRa** | Pointer to **int64** | IPv6 Router Solicitation (RS) and Router Advertisement (RA) packets. | [optional] 
**Ssdp** | Pointer to **int64** | Simple Service Discovery Protocol (SSDP) packets. | [optional] 

## Methods

### NewApLanMultiIpv6Traffic

`func NewApLanMultiIpv6Traffic() *ApLanMultiIpv6Traffic`

NewApLanMultiIpv6Traffic instantiates a new ApLanMultiIpv6Traffic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApLanMultiIpv6TrafficWithDefaults

`func NewApLanMultiIpv6TrafficWithDefaults() *ApLanMultiIpv6Traffic`

NewApLanMultiIpv6TrafficWithDefaults instantiates a new ApLanMultiIpv6Traffic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDhcpV6

`func (o *ApLanMultiIpv6Traffic) GetDhcpV6() int64`

GetDhcpV6 returns the DhcpV6 field if non-nil, zero value otherwise.

### GetDhcpV6Ok

`func (o *ApLanMultiIpv6Traffic) GetDhcpV6Ok() (*int64, bool)`

GetDhcpV6Ok returns a tuple with the DhcpV6 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDhcpV6

`func (o *ApLanMultiIpv6Traffic) SetDhcpV6(v int64)`

SetDhcpV6 sets DhcpV6 field to given value.

### HasDhcpV6

`func (o *ApLanMultiIpv6Traffic) HasDhcpV6() bool`

HasDhcpV6 returns a boolean if a field has been set.

### GetMdns

`func (o *ApLanMultiIpv6Traffic) GetMdns() int64`

GetMdns returns the Mdns field if non-nil, zero value otherwise.

### GetMdnsOk

`func (o *ApLanMultiIpv6Traffic) GetMdnsOk() (*int64, bool)`

GetMdnsOk returns a tuple with the Mdns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMdns

`func (o *ApLanMultiIpv6Traffic) SetMdns(v int64)`

SetMdns sets Mdns field to given value.

### HasMdns

`func (o *ApLanMultiIpv6Traffic) HasMdns() bool`

HasMdns returns a boolean if a field has been set.

### GetMld

`func (o *ApLanMultiIpv6Traffic) GetMld() int64`

GetMld returns the Mld field if non-nil, zero value otherwise.

### GetMldOk

`func (o *ApLanMultiIpv6Traffic) GetMldOk() (*int64, bool)`

GetMldOk returns a tuple with the Mld field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMld

`func (o *ApLanMultiIpv6Traffic) SetMld(v int64)`

SetMld sets Mld field to given value.

### HasMld

`func (o *ApLanMultiIpv6Traffic) HasMld() bool`

HasMld returns a boolean if a field has been set.

### GetNsNa

`func (o *ApLanMultiIpv6Traffic) GetNsNa() int64`

GetNsNa returns the NsNa field if non-nil, zero value otherwise.

### GetNsNaOk

`func (o *ApLanMultiIpv6Traffic) GetNsNaOk() (*int64, bool)`

GetNsNaOk returns a tuple with the NsNa field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNsNa

`func (o *ApLanMultiIpv6Traffic) SetNsNa(v int64)`

SetNsNa sets NsNa field to given value.

### HasNsNa

`func (o *ApLanMultiIpv6Traffic) HasNsNa() bool`

HasNsNa returns a boolean if a field has been set.

### GetRedirect

`func (o *ApLanMultiIpv6Traffic) GetRedirect() int64`

GetRedirect returns the Redirect field if non-nil, zero value otherwise.

### GetRedirectOk

`func (o *ApLanMultiIpv6Traffic) GetRedirectOk() (*int64, bool)`

GetRedirectOk returns a tuple with the Redirect field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRedirect

`func (o *ApLanMultiIpv6Traffic) SetRedirect(v int64)`

SetRedirect sets Redirect field to given value.

### HasRedirect

`func (o *ApLanMultiIpv6Traffic) HasRedirect() bool`

HasRedirect returns a boolean if a field has been set.

### GetRsRa

`func (o *ApLanMultiIpv6Traffic) GetRsRa() int64`

GetRsRa returns the RsRa field if non-nil, zero value otherwise.

### GetRsRaOk

`func (o *ApLanMultiIpv6Traffic) GetRsRaOk() (*int64, bool)`

GetRsRaOk returns a tuple with the RsRa field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRsRa

`func (o *ApLanMultiIpv6Traffic) SetRsRa(v int64)`

SetRsRa sets RsRa field to given value.

### HasRsRa

`func (o *ApLanMultiIpv6Traffic) HasRsRa() bool`

HasRsRa returns a boolean if a field has been set.

### GetSsdp

`func (o *ApLanMultiIpv6Traffic) GetSsdp() int64`

GetSsdp returns the Ssdp field if non-nil, zero value otherwise.

### GetSsdpOk

`func (o *ApLanMultiIpv6Traffic) GetSsdpOk() (*int64, bool)`

GetSsdpOk returns a tuple with the Ssdp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSsdp

`func (o *ApLanMultiIpv6Traffic) SetSsdp(v int64)`

SetSsdp sets Ssdp field to given value.

### HasSsdp

`func (o *ApLanMultiIpv6Traffic) HasSsdp() bool`

HasSsdp returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


