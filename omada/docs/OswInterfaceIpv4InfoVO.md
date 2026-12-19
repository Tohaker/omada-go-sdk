# OswInterfaceIpv4InfoVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DnsList** | Pointer to [**[]OswInterfaceV4DnsInfoVO**](OswInterfaceV4DnsInfoVO.md) | IPv4 DNS server list of the interface. | [optional] 
**Gateway** | Pointer to **string** | IPv4 gateway address of the interface, like 192.168.0.254. | [optional] 
**IpSubnet** | Pointer to **string** | IPv4 address and subnet mask of the interface, like 192.168.0.1/24. | [optional] 

## Methods

### NewOswInterfaceIpv4InfoVO

`func NewOswInterfaceIpv4InfoVO() *OswInterfaceIpv4InfoVO`

NewOswInterfaceIpv4InfoVO instantiates a new OswInterfaceIpv4InfoVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOswInterfaceIpv4InfoVOWithDefaults

`func NewOswInterfaceIpv4InfoVOWithDefaults() *OswInterfaceIpv4InfoVO`

NewOswInterfaceIpv4InfoVOWithDefaults instantiates a new OswInterfaceIpv4InfoVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDnsList

`func (o *OswInterfaceIpv4InfoVO) GetDnsList() []OswInterfaceV4DnsInfoVO`

GetDnsList returns the DnsList field if non-nil, zero value otherwise.

### GetDnsListOk

`func (o *OswInterfaceIpv4InfoVO) GetDnsListOk() (*[]OswInterfaceV4DnsInfoVO, bool)`

GetDnsListOk returns a tuple with the DnsList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsList

`func (o *OswInterfaceIpv4InfoVO) SetDnsList(v []OswInterfaceV4DnsInfoVO)`

SetDnsList sets DnsList field to given value.

### HasDnsList

`func (o *OswInterfaceIpv4InfoVO) HasDnsList() bool`

HasDnsList returns a boolean if a field has been set.

### GetGateway

`func (o *OswInterfaceIpv4InfoVO) GetGateway() string`

GetGateway returns the Gateway field if non-nil, zero value otherwise.

### GetGatewayOk

`func (o *OswInterfaceIpv4InfoVO) GetGatewayOk() (*string, bool)`

GetGatewayOk returns a tuple with the Gateway field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGateway

`func (o *OswInterfaceIpv4InfoVO) SetGateway(v string)`

SetGateway sets Gateway field to given value.

### HasGateway

`func (o *OswInterfaceIpv4InfoVO) HasGateway() bool`

HasGateway returns a boolean if a field has been set.

### GetIpSubnet

`func (o *OswInterfaceIpv4InfoVO) GetIpSubnet() string`

GetIpSubnet returns the IpSubnet field if non-nil, zero value otherwise.

### GetIpSubnetOk

`func (o *OswInterfaceIpv4InfoVO) GetIpSubnetOk() (*string, bool)`

GetIpSubnetOk returns a tuple with the IpSubnet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpSubnet

`func (o *OswInterfaceIpv4InfoVO) SetIpSubnet(v string)`

SetIpSubnet sets IpSubnet field to given value.

### HasIpSubnet

`func (o *OswInterfaceIpv4InfoVO) HasIpSubnet() bool`

HasIpSubnet returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


