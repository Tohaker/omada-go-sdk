# CreateQosRuleResVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FailDevices** | Pointer to [**[]QosRuleDeviceInfo**](QosRuleDeviceInfo.md) | List of device information for which QoS rules failed to be issued. | [optional] 
**Id** | Pointer to **string** | The unique identifier of the created QoS rule. | [optional] 
**SuccessDevices** | Pointer to [**[]QosRuleDeviceInfo**](QosRuleDeviceInfo.md) | List of device information for which QoS rules have been successfully issued. | [optional] 

## Methods

### NewCreateQosRuleResVO

`func NewCreateQosRuleResVO() *CreateQosRuleResVO`

NewCreateQosRuleResVO instantiates a new CreateQosRuleResVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateQosRuleResVOWithDefaults

`func NewCreateQosRuleResVOWithDefaults() *CreateQosRuleResVO`

NewCreateQosRuleResVOWithDefaults instantiates a new CreateQosRuleResVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFailDevices

`func (o *CreateQosRuleResVO) GetFailDevices() []QosRuleDeviceInfo`

GetFailDevices returns the FailDevices field if non-nil, zero value otherwise.

### GetFailDevicesOk

`func (o *CreateQosRuleResVO) GetFailDevicesOk() (*[]QosRuleDeviceInfo, bool)`

GetFailDevicesOk returns a tuple with the FailDevices field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailDevices

`func (o *CreateQosRuleResVO) SetFailDevices(v []QosRuleDeviceInfo)`

SetFailDevices sets FailDevices field to given value.

### HasFailDevices

`func (o *CreateQosRuleResVO) HasFailDevices() bool`

HasFailDevices returns a boolean if a field has been set.

### GetId

`func (o *CreateQosRuleResVO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CreateQosRuleResVO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CreateQosRuleResVO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CreateQosRuleResVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetSuccessDevices

`func (o *CreateQosRuleResVO) GetSuccessDevices() []QosRuleDeviceInfo`

GetSuccessDevices returns the SuccessDevices field if non-nil, zero value otherwise.

### GetSuccessDevicesOk

`func (o *CreateQosRuleResVO) GetSuccessDevicesOk() (*[]QosRuleDeviceInfo, bool)`

GetSuccessDevicesOk returns a tuple with the SuccessDevices field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuccessDevices

`func (o *CreateQosRuleResVO) SetSuccessDevices(v []QosRuleDeviceInfo)`

SetSuccessDevices sets SuccessDevices field to given value.

### HasSuccessDevices

`func (o *CreateQosRuleResVO) HasSuccessDevices() bool`

HasSuccessDevices returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


