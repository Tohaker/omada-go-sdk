# WizardVlanPreConfigOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AffectedDeviceList** | Pointer to [**[]SelectDeviceForVlanVO**](SelectDeviceForVlanVO.md) | Affected device list | [optional] 
**AffectedStackList** | Pointer to [**[]SelectStackForVlanVO**](SelectStackForVlanVO.md) | Affected stack list | [optional] 
**DeviceConfig** | Pointer to [**WizardSelectPortBindingBriefVO**](WizardSelectPortBindingBriefVO.md) | Device config | [optional] 
**LanNetwork** | Pointer to [**LanNetworkQueryOpenApiV3VO**](LanNetworkQueryOpenApiV3VO.md) | Lan network | [optional] 
**NetworkSegmentChanged** | Pointer to **bool** | Indicate whether the network segment change when modifying network | [optional] 
**TotalAffectedDevicesNum** | Pointer to **int32** | Indicate total affected devices num, including devices with ports that have Network Tags Setting set to Allow all | [optional] 

## Methods

### NewWizardVlanPreConfigOpenApiVO

`func NewWizardVlanPreConfigOpenApiVO() *WizardVlanPreConfigOpenApiVO`

NewWizardVlanPreConfigOpenApiVO instantiates a new WizardVlanPreConfigOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWizardVlanPreConfigOpenApiVOWithDefaults

`func NewWizardVlanPreConfigOpenApiVOWithDefaults() *WizardVlanPreConfigOpenApiVO`

NewWizardVlanPreConfigOpenApiVOWithDefaults instantiates a new WizardVlanPreConfigOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAffectedDeviceList

`func (o *WizardVlanPreConfigOpenApiVO) GetAffectedDeviceList() []SelectDeviceForVlanVO`

GetAffectedDeviceList returns the AffectedDeviceList field if non-nil, zero value otherwise.

### GetAffectedDeviceListOk

`func (o *WizardVlanPreConfigOpenApiVO) GetAffectedDeviceListOk() (*[]SelectDeviceForVlanVO, bool)`

GetAffectedDeviceListOk returns a tuple with the AffectedDeviceList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedDeviceList

`func (o *WizardVlanPreConfigOpenApiVO) SetAffectedDeviceList(v []SelectDeviceForVlanVO)`

SetAffectedDeviceList sets AffectedDeviceList field to given value.

### HasAffectedDeviceList

`func (o *WizardVlanPreConfigOpenApiVO) HasAffectedDeviceList() bool`

HasAffectedDeviceList returns a boolean if a field has been set.

### GetAffectedStackList

`func (o *WizardVlanPreConfigOpenApiVO) GetAffectedStackList() []SelectStackForVlanVO`

GetAffectedStackList returns the AffectedStackList field if non-nil, zero value otherwise.

### GetAffectedStackListOk

`func (o *WizardVlanPreConfigOpenApiVO) GetAffectedStackListOk() (*[]SelectStackForVlanVO, bool)`

GetAffectedStackListOk returns a tuple with the AffectedStackList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedStackList

`func (o *WizardVlanPreConfigOpenApiVO) SetAffectedStackList(v []SelectStackForVlanVO)`

SetAffectedStackList sets AffectedStackList field to given value.

### HasAffectedStackList

`func (o *WizardVlanPreConfigOpenApiVO) HasAffectedStackList() bool`

HasAffectedStackList returns a boolean if a field has been set.

### GetDeviceConfig

`func (o *WizardVlanPreConfigOpenApiVO) GetDeviceConfig() WizardSelectPortBindingBriefVO`

GetDeviceConfig returns the DeviceConfig field if non-nil, zero value otherwise.

### GetDeviceConfigOk

`func (o *WizardVlanPreConfigOpenApiVO) GetDeviceConfigOk() (*WizardSelectPortBindingBriefVO, bool)`

GetDeviceConfigOk returns a tuple with the DeviceConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceConfig

`func (o *WizardVlanPreConfigOpenApiVO) SetDeviceConfig(v WizardSelectPortBindingBriefVO)`

SetDeviceConfig sets DeviceConfig field to given value.

### HasDeviceConfig

`func (o *WizardVlanPreConfigOpenApiVO) HasDeviceConfig() bool`

HasDeviceConfig returns a boolean if a field has been set.

### GetLanNetwork

`func (o *WizardVlanPreConfigOpenApiVO) GetLanNetwork() LanNetworkQueryOpenApiV3VO`

GetLanNetwork returns the LanNetwork field if non-nil, zero value otherwise.

### GetLanNetworkOk

`func (o *WizardVlanPreConfigOpenApiVO) GetLanNetworkOk() (*LanNetworkQueryOpenApiV3VO, bool)`

GetLanNetworkOk returns a tuple with the LanNetwork field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanNetwork

`func (o *WizardVlanPreConfigOpenApiVO) SetLanNetwork(v LanNetworkQueryOpenApiV3VO)`

SetLanNetwork sets LanNetwork field to given value.

### HasLanNetwork

`func (o *WizardVlanPreConfigOpenApiVO) HasLanNetwork() bool`

HasLanNetwork returns a boolean if a field has been set.

### GetNetworkSegmentChanged

`func (o *WizardVlanPreConfigOpenApiVO) GetNetworkSegmentChanged() bool`

GetNetworkSegmentChanged returns the NetworkSegmentChanged field if non-nil, zero value otherwise.

### GetNetworkSegmentChangedOk

`func (o *WizardVlanPreConfigOpenApiVO) GetNetworkSegmentChangedOk() (*bool, bool)`

GetNetworkSegmentChangedOk returns a tuple with the NetworkSegmentChanged field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkSegmentChanged

`func (o *WizardVlanPreConfigOpenApiVO) SetNetworkSegmentChanged(v bool)`

SetNetworkSegmentChanged sets NetworkSegmentChanged field to given value.

### HasNetworkSegmentChanged

`func (o *WizardVlanPreConfigOpenApiVO) HasNetworkSegmentChanged() bool`

HasNetworkSegmentChanged returns a boolean if a field has been set.

### GetTotalAffectedDevicesNum

`func (o *WizardVlanPreConfigOpenApiVO) GetTotalAffectedDevicesNum() int32`

GetTotalAffectedDevicesNum returns the TotalAffectedDevicesNum field if non-nil, zero value otherwise.

### GetTotalAffectedDevicesNumOk

`func (o *WizardVlanPreConfigOpenApiVO) GetTotalAffectedDevicesNumOk() (*int32, bool)`

GetTotalAffectedDevicesNumOk returns a tuple with the TotalAffectedDevicesNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalAffectedDevicesNum

`func (o *WizardVlanPreConfigOpenApiVO) SetTotalAffectedDevicesNum(v int32)`

SetTotalAffectedDevicesNum sets TotalAffectedDevicesNum field to given value.

### HasTotalAffectedDevicesNum

`func (o *WizardVlanPreConfigOpenApiVO) HasTotalAffectedDevicesNum() bool`

HasTotalAffectedDevicesNum returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


