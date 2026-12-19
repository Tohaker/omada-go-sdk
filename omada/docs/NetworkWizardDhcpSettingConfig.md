# NetworkWizardDhcpSettingConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enable** | Pointer to **bool** | When value is true, DHCP server is enabled | [optional] 
**IpRangePool** | Pointer to [**[]NetworkWizardDhcpRangeOpenApiVO**](NetworkWizardDhcpRangeOpenApiVO.md) | The list of DHCP Range, which size can&#39;t be more than \&quot;dhcpRangePoolSize\&quot;, \&quot;dhcpRangePoolSize\&quot; can be obtained from &#39;Get LAN network list&#39; interface. | [optional] 

## Methods

### NewNetworkWizardDhcpSettingConfig

`func NewNetworkWizardDhcpSettingConfig() *NetworkWizardDhcpSettingConfig`

NewNetworkWizardDhcpSettingConfig instantiates a new NetworkWizardDhcpSettingConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNetworkWizardDhcpSettingConfigWithDefaults

`func NewNetworkWizardDhcpSettingConfigWithDefaults() *NetworkWizardDhcpSettingConfig`

NewNetworkWizardDhcpSettingConfigWithDefaults instantiates a new NetworkWizardDhcpSettingConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnable

`func (o *NetworkWizardDhcpSettingConfig) GetEnable() bool`

GetEnable returns the Enable field if non-nil, zero value otherwise.

### GetEnableOk

`func (o *NetworkWizardDhcpSettingConfig) GetEnableOk() (*bool, bool)`

GetEnableOk returns a tuple with the Enable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnable

`func (o *NetworkWizardDhcpSettingConfig) SetEnable(v bool)`

SetEnable sets Enable field to given value.

### HasEnable

`func (o *NetworkWizardDhcpSettingConfig) HasEnable() bool`

HasEnable returns a boolean if a field has been set.

### GetIpRangePool

`func (o *NetworkWizardDhcpSettingConfig) GetIpRangePool() []NetworkWizardDhcpRangeOpenApiVO`

GetIpRangePool returns the IpRangePool field if non-nil, zero value otherwise.

### GetIpRangePoolOk

`func (o *NetworkWizardDhcpSettingConfig) GetIpRangePoolOk() (*[]NetworkWizardDhcpRangeOpenApiVO, bool)`

GetIpRangePoolOk returns a tuple with the IpRangePool field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpRangePool

`func (o *NetworkWizardDhcpSettingConfig) SetIpRangePool(v []NetworkWizardDhcpRangeOpenApiVO)`

SetIpRangePool sets IpRangePool field to given value.

### HasIpRangePool

`func (o *NetworkWizardDhcpSettingConfig) HasIpRangePool() bool`

HasIpRangePool returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


