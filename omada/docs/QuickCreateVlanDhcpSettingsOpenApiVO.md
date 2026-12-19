# QuickCreateVlanDhcpSettingsOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DhcpPoolMask** | Pointer to **int32** | DHCP pool mask, value is from 1 to 31. | [optional] 
**Enable** | Pointer to **bool** | When value is true, DHCP server is enabled | [optional] 
**IpRangePool** | Pointer to [**[]DhcpRangeOpenApiVO**](DhcpRangeOpenApiVO.md) | The list of DHCP Range, which size can&#39;t be more than \&quot;dhcpRangePoolSize\&quot;, \&quot;dhcpRangePoolSize\&quot; can be obtained from &#39;Get LAN network list&#39; interface. | [optional] 

## Methods

### NewQuickCreateVlanDhcpSettingsOpenApiVO

`func NewQuickCreateVlanDhcpSettingsOpenApiVO() *QuickCreateVlanDhcpSettingsOpenApiVO`

NewQuickCreateVlanDhcpSettingsOpenApiVO instantiates a new QuickCreateVlanDhcpSettingsOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQuickCreateVlanDhcpSettingsOpenApiVOWithDefaults

`func NewQuickCreateVlanDhcpSettingsOpenApiVOWithDefaults() *QuickCreateVlanDhcpSettingsOpenApiVO`

NewQuickCreateVlanDhcpSettingsOpenApiVOWithDefaults instantiates a new QuickCreateVlanDhcpSettingsOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDhcpPoolMask

`func (o *QuickCreateVlanDhcpSettingsOpenApiVO) GetDhcpPoolMask() int32`

GetDhcpPoolMask returns the DhcpPoolMask field if non-nil, zero value otherwise.

### GetDhcpPoolMaskOk

`func (o *QuickCreateVlanDhcpSettingsOpenApiVO) GetDhcpPoolMaskOk() (*int32, bool)`

GetDhcpPoolMaskOk returns a tuple with the DhcpPoolMask field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDhcpPoolMask

`func (o *QuickCreateVlanDhcpSettingsOpenApiVO) SetDhcpPoolMask(v int32)`

SetDhcpPoolMask sets DhcpPoolMask field to given value.

### HasDhcpPoolMask

`func (o *QuickCreateVlanDhcpSettingsOpenApiVO) HasDhcpPoolMask() bool`

HasDhcpPoolMask returns a boolean if a field has been set.

### GetEnable

`func (o *QuickCreateVlanDhcpSettingsOpenApiVO) GetEnable() bool`

GetEnable returns the Enable field if non-nil, zero value otherwise.

### GetEnableOk

`func (o *QuickCreateVlanDhcpSettingsOpenApiVO) GetEnableOk() (*bool, bool)`

GetEnableOk returns a tuple with the Enable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnable

`func (o *QuickCreateVlanDhcpSettingsOpenApiVO) SetEnable(v bool)`

SetEnable sets Enable field to given value.

### HasEnable

`func (o *QuickCreateVlanDhcpSettingsOpenApiVO) HasEnable() bool`

HasEnable returns a boolean if a field has been set.

### GetIpRangePool

`func (o *QuickCreateVlanDhcpSettingsOpenApiVO) GetIpRangePool() []DhcpRangeOpenApiVO`

GetIpRangePool returns the IpRangePool field if non-nil, zero value otherwise.

### GetIpRangePoolOk

`func (o *QuickCreateVlanDhcpSettingsOpenApiVO) GetIpRangePoolOk() (*[]DhcpRangeOpenApiVO, bool)`

GetIpRangePoolOk returns a tuple with the IpRangePool field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpRangePool

`func (o *QuickCreateVlanDhcpSettingsOpenApiVO) SetIpRangePool(v []DhcpRangeOpenApiVO)`

SetIpRangePool sets IpRangePool field to given value.

### HasIpRangePool

`func (o *QuickCreateVlanDhcpSettingsOpenApiVO) HasIpRangePool() bool`

HasIpRangePool returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


