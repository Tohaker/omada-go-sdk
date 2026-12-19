# NetworkWizardCreateVlanParamOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DeviceConfig** | [**WizardSelectPortBindingBriefVO**](WizardSelectPortBindingBriefVO.md) | Device config. | 
**LanNetwork** | [**NetworkWizardVlanOpenApiVO**](NetworkWizardVlanOpenApiVO.md) | Lan network. | 

## Methods

### NewNetworkWizardCreateVlanParamOpenApiVO

`func NewNetworkWizardCreateVlanParamOpenApiVO(deviceConfig WizardSelectPortBindingBriefVO, lanNetwork NetworkWizardVlanOpenApiVO, ) *NetworkWizardCreateVlanParamOpenApiVO`

NewNetworkWizardCreateVlanParamOpenApiVO instantiates a new NetworkWizardCreateVlanParamOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNetworkWizardCreateVlanParamOpenApiVOWithDefaults

`func NewNetworkWizardCreateVlanParamOpenApiVOWithDefaults() *NetworkWizardCreateVlanParamOpenApiVO`

NewNetworkWizardCreateVlanParamOpenApiVOWithDefaults instantiates a new NetworkWizardCreateVlanParamOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeviceConfig

`func (o *NetworkWizardCreateVlanParamOpenApiVO) GetDeviceConfig() WizardSelectPortBindingBriefVO`

GetDeviceConfig returns the DeviceConfig field if non-nil, zero value otherwise.

### GetDeviceConfigOk

`func (o *NetworkWizardCreateVlanParamOpenApiVO) GetDeviceConfigOk() (*WizardSelectPortBindingBriefVO, bool)`

GetDeviceConfigOk returns a tuple with the DeviceConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceConfig

`func (o *NetworkWizardCreateVlanParamOpenApiVO) SetDeviceConfig(v WizardSelectPortBindingBriefVO)`

SetDeviceConfig sets DeviceConfig field to given value.


### GetLanNetwork

`func (o *NetworkWizardCreateVlanParamOpenApiVO) GetLanNetwork() NetworkWizardVlanOpenApiVO`

GetLanNetwork returns the LanNetwork field if non-nil, zero value otherwise.

### GetLanNetworkOk

`func (o *NetworkWizardCreateVlanParamOpenApiVO) GetLanNetworkOk() (*NetworkWizardVlanOpenApiVO, bool)`

GetLanNetworkOk returns a tuple with the LanNetwork field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanNetwork

`func (o *NetworkWizardCreateVlanParamOpenApiVO) SetLanNetwork(v NetworkWizardVlanOpenApiVO)`

SetLanNetwork sets LanNetwork field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


