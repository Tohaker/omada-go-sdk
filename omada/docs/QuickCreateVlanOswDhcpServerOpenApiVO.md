# QuickCreateVlanOswDhcpServerOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DhcpPoolMask** | Pointer to **int32** | DHCP pool mask, value is from 1 to 31. | [optional] 
**Gateway** | Pointer to **string** | Gateway IP, like 192.168.0.1 | [optional] 
**Ip** | Pointer to **string** | DHCP Server IP, like 192.168.0.1. | [optional] 
**Netmask** | Pointer to **string** | Parameter [netmask] should be within the range of 1-30 | [optional] 
**PriDns** | Pointer to **string** | Primary DNS, like 192.0.0.1 | [optional] 
**Range** | Pointer to [**[]OswDhcpServerRangeOpenApiVO**](OswDhcpServerRangeOpenApiVO.md) | The list of DHCP Range | [optional] 
**SndDns** | Pointer to **string** | Second DNS, like 8.8.8.8 | [optional] 

## Methods

### NewQuickCreateVlanOswDhcpServerOpenApiVO

`func NewQuickCreateVlanOswDhcpServerOpenApiVO() *QuickCreateVlanOswDhcpServerOpenApiVO`

NewQuickCreateVlanOswDhcpServerOpenApiVO instantiates a new QuickCreateVlanOswDhcpServerOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQuickCreateVlanOswDhcpServerOpenApiVOWithDefaults

`func NewQuickCreateVlanOswDhcpServerOpenApiVOWithDefaults() *QuickCreateVlanOswDhcpServerOpenApiVO`

NewQuickCreateVlanOswDhcpServerOpenApiVOWithDefaults instantiates a new QuickCreateVlanOswDhcpServerOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDhcpPoolMask

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) GetDhcpPoolMask() int32`

GetDhcpPoolMask returns the DhcpPoolMask field if non-nil, zero value otherwise.

### GetDhcpPoolMaskOk

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) GetDhcpPoolMaskOk() (*int32, bool)`

GetDhcpPoolMaskOk returns a tuple with the DhcpPoolMask field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDhcpPoolMask

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) SetDhcpPoolMask(v int32)`

SetDhcpPoolMask sets DhcpPoolMask field to given value.

### HasDhcpPoolMask

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) HasDhcpPoolMask() bool`

HasDhcpPoolMask returns a boolean if a field has been set.

### GetGateway

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) GetGateway() string`

GetGateway returns the Gateway field if non-nil, zero value otherwise.

### GetGatewayOk

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) GetGatewayOk() (*string, bool)`

GetGatewayOk returns a tuple with the Gateway field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGateway

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) SetGateway(v string)`

SetGateway sets Gateway field to given value.

### HasGateway

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) HasGateway() bool`

HasGateway returns a boolean if a field has been set.

### GetIp

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) SetIp(v string)`

SetIp sets Ip field to given value.

### HasIp

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) HasIp() bool`

HasIp returns a boolean if a field has been set.

### GetNetmask

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) GetNetmask() string`

GetNetmask returns the Netmask field if non-nil, zero value otherwise.

### GetNetmaskOk

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) GetNetmaskOk() (*string, bool)`

GetNetmaskOk returns a tuple with the Netmask field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetmask

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) SetNetmask(v string)`

SetNetmask sets Netmask field to given value.

### HasNetmask

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) HasNetmask() bool`

HasNetmask returns a boolean if a field has been set.

### GetPriDns

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) GetPriDns() string`

GetPriDns returns the PriDns field if non-nil, zero value otherwise.

### GetPriDnsOk

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) GetPriDnsOk() (*string, bool)`

GetPriDnsOk returns a tuple with the PriDns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriDns

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) SetPriDns(v string)`

SetPriDns sets PriDns field to given value.

### HasPriDns

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) HasPriDns() bool`

HasPriDns returns a boolean if a field has been set.

### GetRange

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) GetRange() []OswDhcpServerRangeOpenApiVO`

GetRange returns the Range field if non-nil, zero value otherwise.

### GetRangeOk

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) GetRangeOk() (*[]OswDhcpServerRangeOpenApiVO, bool)`

GetRangeOk returns a tuple with the Range field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRange

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) SetRange(v []OswDhcpServerRangeOpenApiVO)`

SetRange sets Range field to given value.

### HasRange

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) HasRange() bool`

HasRange returns a boolean if a field has been set.

### GetSndDns

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) GetSndDns() string`

GetSndDns returns the SndDns field if non-nil, zero value otherwise.

### GetSndDnsOk

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) GetSndDnsOk() (*string, bool)`

GetSndDnsOk returns a tuple with the SndDns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSndDns

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) SetSndDns(v string)`

SetSndDns sets SndDns field to given value.

### HasSndDns

`func (o *QuickCreateVlanOswDhcpServerOpenApiVO) HasSndDns() bool`

HasSndDns returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


