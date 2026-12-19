# WizardSelectPortBindingVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AssignIpDeviceMac** | Pointer to **string** | Assign Ip Device Mac. | [optional] 
**AssignIpDeviceType** | **int32** | Assign Ip Device Type. It should be a value as follows: 1: gateway 2: switch 0: third-party | 
**AssignIpStackId** | Pointer to **string** | Assign Ip Stack Id, only valid when assigned ip device is a stack. | [optional] 
**DeviceList** | Pointer to [**[]PortBindingVO**](PortBindingVO.md) | Device List | [optional] 
**FlowControlEnable** | Pointer to **bool** | Enable Flow Control, only valid when creating network. | [optional] 
**InternetPorts** | Pointer to **[]string** | Internet Ports | [optional] 
**PortIsolationEnable** | Pointer to **bool** | Enable Port Isolation, only valid when creating network. | [optional] 
**QosQueueEnable** | Pointer to **bool** | The switch of QoS queue. | [optional] 
**QueueId** | Pointer to **int32** | QoS queue Id. Range From 0-7 | [optional] 
**TagIds** | Pointer to **[]string** | Tag ID List | [optional] 
**Vlan** | Pointer to **int32** | vlan, only valid when vlanType is 0 (single vlan) | [optional] 
**VlanType** | **int32** | Network type, It should be a value as follows : 0:single vlan 1:multi vlan | 
**Vlans** | Pointer to **string** | vlans, only valid when vlanType is 1 (multi vlan). VLAN format: 200, 1-100. | [optional] 

## Methods

### NewWizardSelectPortBindingVO

`func NewWizardSelectPortBindingVO(assignIpDeviceType int32, vlanType int32, ) *WizardSelectPortBindingVO`

NewWizardSelectPortBindingVO instantiates a new WizardSelectPortBindingVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWizardSelectPortBindingVOWithDefaults

`func NewWizardSelectPortBindingVOWithDefaults() *WizardSelectPortBindingVO`

NewWizardSelectPortBindingVOWithDefaults instantiates a new WizardSelectPortBindingVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAssignIpDeviceMac

`func (o *WizardSelectPortBindingVO) GetAssignIpDeviceMac() string`

GetAssignIpDeviceMac returns the AssignIpDeviceMac field if non-nil, zero value otherwise.

### GetAssignIpDeviceMacOk

`func (o *WizardSelectPortBindingVO) GetAssignIpDeviceMacOk() (*string, bool)`

GetAssignIpDeviceMacOk returns a tuple with the AssignIpDeviceMac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignIpDeviceMac

`func (o *WizardSelectPortBindingVO) SetAssignIpDeviceMac(v string)`

SetAssignIpDeviceMac sets AssignIpDeviceMac field to given value.

### HasAssignIpDeviceMac

`func (o *WizardSelectPortBindingVO) HasAssignIpDeviceMac() bool`

HasAssignIpDeviceMac returns a boolean if a field has been set.

### GetAssignIpDeviceType

`func (o *WizardSelectPortBindingVO) GetAssignIpDeviceType() int32`

GetAssignIpDeviceType returns the AssignIpDeviceType field if non-nil, zero value otherwise.

### GetAssignIpDeviceTypeOk

`func (o *WizardSelectPortBindingVO) GetAssignIpDeviceTypeOk() (*int32, bool)`

GetAssignIpDeviceTypeOk returns a tuple with the AssignIpDeviceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignIpDeviceType

`func (o *WizardSelectPortBindingVO) SetAssignIpDeviceType(v int32)`

SetAssignIpDeviceType sets AssignIpDeviceType field to given value.


### GetAssignIpStackId

`func (o *WizardSelectPortBindingVO) GetAssignIpStackId() string`

GetAssignIpStackId returns the AssignIpStackId field if non-nil, zero value otherwise.

### GetAssignIpStackIdOk

`func (o *WizardSelectPortBindingVO) GetAssignIpStackIdOk() (*string, bool)`

GetAssignIpStackIdOk returns a tuple with the AssignIpStackId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignIpStackId

`func (o *WizardSelectPortBindingVO) SetAssignIpStackId(v string)`

SetAssignIpStackId sets AssignIpStackId field to given value.

### HasAssignIpStackId

`func (o *WizardSelectPortBindingVO) HasAssignIpStackId() bool`

HasAssignIpStackId returns a boolean if a field has been set.

### GetDeviceList

`func (o *WizardSelectPortBindingVO) GetDeviceList() []PortBindingVO`

GetDeviceList returns the DeviceList field if non-nil, zero value otherwise.

### GetDeviceListOk

`func (o *WizardSelectPortBindingVO) GetDeviceListOk() (*[]PortBindingVO, bool)`

GetDeviceListOk returns a tuple with the DeviceList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceList

`func (o *WizardSelectPortBindingVO) SetDeviceList(v []PortBindingVO)`

SetDeviceList sets DeviceList field to given value.

### HasDeviceList

`func (o *WizardSelectPortBindingVO) HasDeviceList() bool`

HasDeviceList returns a boolean if a field has been set.

### GetFlowControlEnable

`func (o *WizardSelectPortBindingVO) GetFlowControlEnable() bool`

GetFlowControlEnable returns the FlowControlEnable field if non-nil, zero value otherwise.

### GetFlowControlEnableOk

`func (o *WizardSelectPortBindingVO) GetFlowControlEnableOk() (*bool, bool)`

GetFlowControlEnableOk returns a tuple with the FlowControlEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlowControlEnable

`func (o *WizardSelectPortBindingVO) SetFlowControlEnable(v bool)`

SetFlowControlEnable sets FlowControlEnable field to given value.

### HasFlowControlEnable

`func (o *WizardSelectPortBindingVO) HasFlowControlEnable() bool`

HasFlowControlEnable returns a boolean if a field has been set.

### GetInternetPorts

`func (o *WizardSelectPortBindingVO) GetInternetPorts() []string`

GetInternetPorts returns the InternetPorts field if non-nil, zero value otherwise.

### GetInternetPortsOk

`func (o *WizardSelectPortBindingVO) GetInternetPortsOk() (*[]string, bool)`

GetInternetPortsOk returns a tuple with the InternetPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInternetPorts

`func (o *WizardSelectPortBindingVO) SetInternetPorts(v []string)`

SetInternetPorts sets InternetPorts field to given value.

### HasInternetPorts

`func (o *WizardSelectPortBindingVO) HasInternetPorts() bool`

HasInternetPorts returns a boolean if a field has been set.

### GetPortIsolationEnable

`func (o *WizardSelectPortBindingVO) GetPortIsolationEnable() bool`

GetPortIsolationEnable returns the PortIsolationEnable field if non-nil, zero value otherwise.

### GetPortIsolationEnableOk

`func (o *WizardSelectPortBindingVO) GetPortIsolationEnableOk() (*bool, bool)`

GetPortIsolationEnableOk returns a tuple with the PortIsolationEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortIsolationEnable

`func (o *WizardSelectPortBindingVO) SetPortIsolationEnable(v bool)`

SetPortIsolationEnable sets PortIsolationEnable field to given value.

### HasPortIsolationEnable

`func (o *WizardSelectPortBindingVO) HasPortIsolationEnable() bool`

HasPortIsolationEnable returns a boolean if a field has been set.

### GetQosQueueEnable

`func (o *WizardSelectPortBindingVO) GetQosQueueEnable() bool`

GetQosQueueEnable returns the QosQueueEnable field if non-nil, zero value otherwise.

### GetQosQueueEnableOk

`func (o *WizardSelectPortBindingVO) GetQosQueueEnableOk() (*bool, bool)`

GetQosQueueEnableOk returns a tuple with the QosQueueEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQosQueueEnable

`func (o *WizardSelectPortBindingVO) SetQosQueueEnable(v bool)`

SetQosQueueEnable sets QosQueueEnable field to given value.

### HasQosQueueEnable

`func (o *WizardSelectPortBindingVO) HasQosQueueEnable() bool`

HasQosQueueEnable returns a boolean if a field has been set.

### GetQueueId

`func (o *WizardSelectPortBindingVO) GetQueueId() int32`

GetQueueId returns the QueueId field if non-nil, zero value otherwise.

### GetQueueIdOk

`func (o *WizardSelectPortBindingVO) GetQueueIdOk() (*int32, bool)`

GetQueueIdOk returns a tuple with the QueueId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueueId

`func (o *WizardSelectPortBindingVO) SetQueueId(v int32)`

SetQueueId sets QueueId field to given value.

### HasQueueId

`func (o *WizardSelectPortBindingVO) HasQueueId() bool`

HasQueueId returns a boolean if a field has been set.

### GetTagIds

`func (o *WizardSelectPortBindingVO) GetTagIds() []string`

GetTagIds returns the TagIds field if non-nil, zero value otherwise.

### GetTagIdsOk

`func (o *WizardSelectPortBindingVO) GetTagIdsOk() (*[]string, bool)`

GetTagIdsOk returns a tuple with the TagIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagIds

`func (o *WizardSelectPortBindingVO) SetTagIds(v []string)`

SetTagIds sets TagIds field to given value.

### HasTagIds

`func (o *WizardSelectPortBindingVO) HasTagIds() bool`

HasTagIds returns a boolean if a field has been set.

### GetVlan

`func (o *WizardSelectPortBindingVO) GetVlan() int32`

GetVlan returns the Vlan field if non-nil, zero value otherwise.

### GetVlanOk

`func (o *WizardSelectPortBindingVO) GetVlanOk() (*int32, bool)`

GetVlanOk returns a tuple with the Vlan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlan

`func (o *WizardSelectPortBindingVO) SetVlan(v int32)`

SetVlan sets Vlan field to given value.

### HasVlan

`func (o *WizardSelectPortBindingVO) HasVlan() bool`

HasVlan returns a boolean if a field has been set.

### GetVlanType

`func (o *WizardSelectPortBindingVO) GetVlanType() int32`

GetVlanType returns the VlanType field if non-nil, zero value otherwise.

### GetVlanTypeOk

`func (o *WizardSelectPortBindingVO) GetVlanTypeOk() (*int32, bool)`

GetVlanTypeOk returns a tuple with the VlanType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlanType

`func (o *WizardSelectPortBindingVO) SetVlanType(v int32)`

SetVlanType sets VlanType field to given value.


### GetVlans

`func (o *WizardSelectPortBindingVO) GetVlans() string`

GetVlans returns the Vlans field if non-nil, zero value otherwise.

### GetVlansOk

`func (o *WizardSelectPortBindingVO) GetVlansOk() (*string, bool)`

GetVlansOk returns a tuple with the Vlans field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlans

`func (o *WizardSelectPortBindingVO) SetVlans(v string)`

SetVlans sets Vlans field to given value.

### HasVlans

`func (o *WizardSelectPortBindingVO) HasVlans() bool`

HasVlans returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


