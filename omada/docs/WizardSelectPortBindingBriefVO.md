# WizardSelectPortBindingBriefVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DeviceList** | Pointer to [**[]PortBindingVO**](PortBindingVO.md) | Device List | [optional] 
**FlowControlEnable** | Pointer to **bool** | Enable Flow Control, only valid when creating network. | [optional] 
**InternetPorts** | Pointer to **[]string** | Internet Ports | [optional] 
**PortIsolationEnable** | Pointer to **bool** | Enable Port Isolation, only valid when creating network. | [optional] 
**QosQueueEnable** | Pointer to **bool** | The switch of QoS queue. | [optional] 
**QueueId** | Pointer to **int32** | QoS queue Id. Range From 0-7 | [optional] 
**TagIds** | Pointer to **[]string** | Tag ID Set | [optional] 

## Methods

### NewWizardSelectPortBindingBriefVO

`func NewWizardSelectPortBindingBriefVO() *WizardSelectPortBindingBriefVO`

NewWizardSelectPortBindingBriefVO instantiates a new WizardSelectPortBindingBriefVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWizardSelectPortBindingBriefVOWithDefaults

`func NewWizardSelectPortBindingBriefVOWithDefaults() *WizardSelectPortBindingBriefVO`

NewWizardSelectPortBindingBriefVOWithDefaults instantiates a new WizardSelectPortBindingBriefVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeviceList

`func (o *WizardSelectPortBindingBriefVO) GetDeviceList() []PortBindingVO`

GetDeviceList returns the DeviceList field if non-nil, zero value otherwise.

### GetDeviceListOk

`func (o *WizardSelectPortBindingBriefVO) GetDeviceListOk() (*[]PortBindingVO, bool)`

GetDeviceListOk returns a tuple with the DeviceList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceList

`func (o *WizardSelectPortBindingBriefVO) SetDeviceList(v []PortBindingVO)`

SetDeviceList sets DeviceList field to given value.

### HasDeviceList

`func (o *WizardSelectPortBindingBriefVO) HasDeviceList() bool`

HasDeviceList returns a boolean if a field has been set.

### GetFlowControlEnable

`func (o *WizardSelectPortBindingBriefVO) GetFlowControlEnable() bool`

GetFlowControlEnable returns the FlowControlEnable field if non-nil, zero value otherwise.

### GetFlowControlEnableOk

`func (o *WizardSelectPortBindingBriefVO) GetFlowControlEnableOk() (*bool, bool)`

GetFlowControlEnableOk returns a tuple with the FlowControlEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlowControlEnable

`func (o *WizardSelectPortBindingBriefVO) SetFlowControlEnable(v bool)`

SetFlowControlEnable sets FlowControlEnable field to given value.

### HasFlowControlEnable

`func (o *WizardSelectPortBindingBriefVO) HasFlowControlEnable() bool`

HasFlowControlEnable returns a boolean if a field has been set.

### GetInternetPorts

`func (o *WizardSelectPortBindingBriefVO) GetInternetPorts() []string`

GetInternetPorts returns the InternetPorts field if non-nil, zero value otherwise.

### GetInternetPortsOk

`func (o *WizardSelectPortBindingBriefVO) GetInternetPortsOk() (*[]string, bool)`

GetInternetPortsOk returns a tuple with the InternetPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInternetPorts

`func (o *WizardSelectPortBindingBriefVO) SetInternetPorts(v []string)`

SetInternetPorts sets InternetPorts field to given value.

### HasInternetPorts

`func (o *WizardSelectPortBindingBriefVO) HasInternetPorts() bool`

HasInternetPorts returns a boolean if a field has been set.

### GetPortIsolationEnable

`func (o *WizardSelectPortBindingBriefVO) GetPortIsolationEnable() bool`

GetPortIsolationEnable returns the PortIsolationEnable field if non-nil, zero value otherwise.

### GetPortIsolationEnableOk

`func (o *WizardSelectPortBindingBriefVO) GetPortIsolationEnableOk() (*bool, bool)`

GetPortIsolationEnableOk returns a tuple with the PortIsolationEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortIsolationEnable

`func (o *WizardSelectPortBindingBriefVO) SetPortIsolationEnable(v bool)`

SetPortIsolationEnable sets PortIsolationEnable field to given value.

### HasPortIsolationEnable

`func (o *WizardSelectPortBindingBriefVO) HasPortIsolationEnable() bool`

HasPortIsolationEnable returns a boolean if a field has been set.

### GetQosQueueEnable

`func (o *WizardSelectPortBindingBriefVO) GetQosQueueEnable() bool`

GetQosQueueEnable returns the QosQueueEnable field if non-nil, zero value otherwise.

### GetQosQueueEnableOk

`func (o *WizardSelectPortBindingBriefVO) GetQosQueueEnableOk() (*bool, bool)`

GetQosQueueEnableOk returns a tuple with the QosQueueEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQosQueueEnable

`func (o *WizardSelectPortBindingBriefVO) SetQosQueueEnable(v bool)`

SetQosQueueEnable sets QosQueueEnable field to given value.

### HasQosQueueEnable

`func (o *WizardSelectPortBindingBriefVO) HasQosQueueEnable() bool`

HasQosQueueEnable returns a boolean if a field has been set.

### GetQueueId

`func (o *WizardSelectPortBindingBriefVO) GetQueueId() int32`

GetQueueId returns the QueueId field if non-nil, zero value otherwise.

### GetQueueIdOk

`func (o *WizardSelectPortBindingBriefVO) GetQueueIdOk() (*int32, bool)`

GetQueueIdOk returns a tuple with the QueueId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueueId

`func (o *WizardSelectPortBindingBriefVO) SetQueueId(v int32)`

SetQueueId sets QueueId field to given value.

### HasQueueId

`func (o *WizardSelectPortBindingBriefVO) HasQueueId() bool`

HasQueueId returns a boolean if a field has been set.

### GetTagIds

`func (o *WizardSelectPortBindingBriefVO) GetTagIds() []string`

GetTagIds returns the TagIds field if non-nil, zero value otherwise.

### GetTagIdsOk

`func (o *WizardSelectPortBindingBriefVO) GetTagIdsOk() (*[]string, bool)`

GetTagIdsOk returns a tuple with the TagIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagIds

`func (o *WizardSelectPortBindingBriefVO) SetTagIds(v []string)`

SetTagIds sets TagIds field to given value.

### HasTagIds

`func (o *WizardSelectPortBindingBriefVO) HasTagIds() bool`

HasTagIds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


