# ApLanMultiTraffic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Arp** | Pointer to **int64** | Address Resolution Protocol (ARP) packets. | [optional] 
**Ipv4** | Pointer to [**ApLanMultiIpv4Traffic**](ApLanMultiIpv4Traffic.md) | IPv4 multicast packet counters. | [optional] 
**Ipv6** | Pointer to [**ApLanMultiIpv6Traffic**](ApLanMultiIpv6Traffic.md) | IPv6 multicast packet counters. | [optional] 
**OtherBroad** | Pointer to **int64** | Broadcast packets not classified separately. | [optional] 
**OtherMulti** | Pointer to **int64** | Multicast packets not classified separately. | [optional] 

## Methods

### NewApLanMultiTraffic

`func NewApLanMultiTraffic() *ApLanMultiTraffic`

NewApLanMultiTraffic instantiates a new ApLanMultiTraffic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApLanMultiTrafficWithDefaults

`func NewApLanMultiTrafficWithDefaults() *ApLanMultiTraffic`

NewApLanMultiTrafficWithDefaults instantiates a new ApLanMultiTraffic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetArp

`func (o *ApLanMultiTraffic) GetArp() int64`

GetArp returns the Arp field if non-nil, zero value otherwise.

### GetArpOk

`func (o *ApLanMultiTraffic) GetArpOk() (*int64, bool)`

GetArpOk returns a tuple with the Arp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArp

`func (o *ApLanMultiTraffic) SetArp(v int64)`

SetArp sets Arp field to given value.

### HasArp

`func (o *ApLanMultiTraffic) HasArp() bool`

HasArp returns a boolean if a field has been set.

### GetIpv4

`func (o *ApLanMultiTraffic) GetIpv4() ApLanMultiIpv4Traffic`

GetIpv4 returns the Ipv4 field if non-nil, zero value otherwise.

### GetIpv4Ok

`func (o *ApLanMultiTraffic) GetIpv4Ok() (*ApLanMultiIpv4Traffic, bool)`

GetIpv4Ok returns a tuple with the Ipv4 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv4

`func (o *ApLanMultiTraffic) SetIpv4(v ApLanMultiIpv4Traffic)`

SetIpv4 sets Ipv4 field to given value.

### HasIpv4

`func (o *ApLanMultiTraffic) HasIpv4() bool`

HasIpv4 returns a boolean if a field has been set.

### GetIpv6

`func (o *ApLanMultiTraffic) GetIpv6() ApLanMultiIpv6Traffic`

GetIpv6 returns the Ipv6 field if non-nil, zero value otherwise.

### GetIpv6Ok

`func (o *ApLanMultiTraffic) GetIpv6Ok() (*ApLanMultiIpv6Traffic, bool)`

GetIpv6Ok returns a tuple with the Ipv6 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv6

`func (o *ApLanMultiTraffic) SetIpv6(v ApLanMultiIpv6Traffic)`

SetIpv6 sets Ipv6 field to given value.

### HasIpv6

`func (o *ApLanMultiTraffic) HasIpv6() bool`

HasIpv6 returns a boolean if a field has been set.

### GetOtherBroad

`func (o *ApLanMultiTraffic) GetOtherBroad() int64`

GetOtherBroad returns the OtherBroad field if non-nil, zero value otherwise.

### GetOtherBroadOk

`func (o *ApLanMultiTraffic) GetOtherBroadOk() (*int64, bool)`

GetOtherBroadOk returns a tuple with the OtherBroad field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOtherBroad

`func (o *ApLanMultiTraffic) SetOtherBroad(v int64)`

SetOtherBroad sets OtherBroad field to given value.

### HasOtherBroad

`func (o *ApLanMultiTraffic) HasOtherBroad() bool`

HasOtherBroad returns a boolean if a field has been set.

### GetOtherMulti

`func (o *ApLanMultiTraffic) GetOtherMulti() int64`

GetOtherMulti returns the OtherMulti field if non-nil, zero value otherwise.

### GetOtherMultiOk

`func (o *ApLanMultiTraffic) GetOtherMultiOk() (*int64, bool)`

GetOtherMultiOk returns a tuple with the OtherMulti field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOtherMulti

`func (o *ApLanMultiTraffic) SetOtherMulti(v int64)`

SetOtherMulti sets OtherMulti field to given value.

### HasOtherMulti

`func (o *ApLanMultiTraffic) HasOtherMulti() bool`

HasOtherMulti returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


