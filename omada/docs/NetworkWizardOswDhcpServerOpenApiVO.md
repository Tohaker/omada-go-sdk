# NetworkWizardOswDhcpServerOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Gateway** | Pointer to **string** | Gateway IP, like 192.168.0.1 | [optional] 
**Ip** | **string** | DHCP Server IP, like 192.168.0.1. | 
**Netmask** | **string** | Parameter [netmask] should be within the range of 1-31 | 
**PriDns** | Pointer to **string** | Primary DNS, like 192.0.0.1 | [optional] 
**Range** | Pointer to [**[]NetworkWizardOswDhcpServerRangeOpenApiVO**](NetworkWizardOswDhcpServerRangeOpenApiVO.md) | The list of DHCP Range | [optional] 
**SndDns** | Pointer to **string** | Second DNS, like 8.8.8.8 | [optional] 

## Methods

### NewNetworkWizardOswDhcpServerOpenApiVO

`func NewNetworkWizardOswDhcpServerOpenApiVO(ip string, netmask string, ) *NetworkWizardOswDhcpServerOpenApiVO`

NewNetworkWizardOswDhcpServerOpenApiVO instantiates a new NetworkWizardOswDhcpServerOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNetworkWizardOswDhcpServerOpenApiVOWithDefaults

`func NewNetworkWizardOswDhcpServerOpenApiVOWithDefaults() *NetworkWizardOswDhcpServerOpenApiVO`

NewNetworkWizardOswDhcpServerOpenApiVOWithDefaults instantiates a new NetworkWizardOswDhcpServerOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGateway

`func (o *NetworkWizardOswDhcpServerOpenApiVO) GetGateway() string`

GetGateway returns the Gateway field if non-nil, zero value otherwise.

### GetGatewayOk

`func (o *NetworkWizardOswDhcpServerOpenApiVO) GetGatewayOk() (*string, bool)`

GetGatewayOk returns a tuple with the Gateway field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGateway

`func (o *NetworkWizardOswDhcpServerOpenApiVO) SetGateway(v string)`

SetGateway sets Gateway field to given value.

### HasGateway

`func (o *NetworkWizardOswDhcpServerOpenApiVO) HasGateway() bool`

HasGateway returns a boolean if a field has been set.

### GetIp

`func (o *NetworkWizardOswDhcpServerOpenApiVO) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *NetworkWizardOswDhcpServerOpenApiVO) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *NetworkWizardOswDhcpServerOpenApiVO) SetIp(v string)`

SetIp sets Ip field to given value.


### GetNetmask

`func (o *NetworkWizardOswDhcpServerOpenApiVO) GetNetmask() string`

GetNetmask returns the Netmask field if non-nil, zero value otherwise.

### GetNetmaskOk

`func (o *NetworkWizardOswDhcpServerOpenApiVO) GetNetmaskOk() (*string, bool)`

GetNetmaskOk returns a tuple with the Netmask field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetmask

`func (o *NetworkWizardOswDhcpServerOpenApiVO) SetNetmask(v string)`

SetNetmask sets Netmask field to given value.


### GetPriDns

`func (o *NetworkWizardOswDhcpServerOpenApiVO) GetPriDns() string`

GetPriDns returns the PriDns field if non-nil, zero value otherwise.

### GetPriDnsOk

`func (o *NetworkWizardOswDhcpServerOpenApiVO) GetPriDnsOk() (*string, bool)`

GetPriDnsOk returns a tuple with the PriDns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriDns

`func (o *NetworkWizardOswDhcpServerOpenApiVO) SetPriDns(v string)`

SetPriDns sets PriDns field to given value.

### HasPriDns

`func (o *NetworkWizardOswDhcpServerOpenApiVO) HasPriDns() bool`

HasPriDns returns a boolean if a field has been set.

### GetRange

`func (o *NetworkWizardOswDhcpServerOpenApiVO) GetRange() []NetworkWizardOswDhcpServerRangeOpenApiVO`

GetRange returns the Range field if non-nil, zero value otherwise.

### GetRangeOk

`func (o *NetworkWizardOswDhcpServerOpenApiVO) GetRangeOk() (*[]NetworkWizardOswDhcpServerRangeOpenApiVO, bool)`

GetRangeOk returns a tuple with the Range field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRange

`func (o *NetworkWizardOswDhcpServerOpenApiVO) SetRange(v []NetworkWizardOswDhcpServerRangeOpenApiVO)`

SetRange sets Range field to given value.

### HasRange

`func (o *NetworkWizardOswDhcpServerOpenApiVO) HasRange() bool`

HasRange returns a boolean if a field has been set.

### GetSndDns

`func (o *NetworkWizardOswDhcpServerOpenApiVO) GetSndDns() string`

GetSndDns returns the SndDns field if non-nil, zero value otherwise.

### GetSndDnsOk

`func (o *NetworkWizardOswDhcpServerOpenApiVO) GetSndDnsOk() (*string, bool)`

GetSndDnsOk returns a tuple with the SndDns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSndDns

`func (o *NetworkWizardOswDhcpServerOpenApiVO) SetSndDns(v string)`

SetSndDns sets SndDns field to given value.

### HasSndDns

`func (o *NetworkWizardOswDhcpServerOpenApiVO) HasSndDns() bool`

HasSndDns returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


