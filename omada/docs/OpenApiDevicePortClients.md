# OpenApiDevicePortClients

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DeviceMac** | Pointer to **string** | Queried device MAC. Null for a stack query. | [optional] 
**Ports** | Pointer to [**[]OpenApiPortClientSummary**](OpenApiPortClientSummary.md) | Non-empty physical-port and LAG summaries. Empty array when none. | [optional] 
**Stack** | Pointer to **bool** | Whether this is a stack query. | [optional] 
**StackId** | Pointer to **string** | Queried stack ID. Null for a device query. | [optional] 
**TotalClientNum** | Pointer to **int32** | Sum of all physical-port and LAG client counts before truncation. | [optional] 

## Methods

### NewOpenApiDevicePortClients

`func NewOpenApiDevicePortClients() *OpenApiDevicePortClients`

NewOpenApiDevicePortClients instantiates a new OpenApiDevicePortClients object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpenApiDevicePortClientsWithDefaults

`func NewOpenApiDevicePortClientsWithDefaults() *OpenApiDevicePortClients`

NewOpenApiDevicePortClientsWithDefaults instantiates a new OpenApiDevicePortClients object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeviceMac

`func (o *OpenApiDevicePortClients) GetDeviceMac() string`

GetDeviceMac returns the DeviceMac field if non-nil, zero value otherwise.

### GetDeviceMacOk

`func (o *OpenApiDevicePortClients) GetDeviceMacOk() (*string, bool)`

GetDeviceMacOk returns a tuple with the DeviceMac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceMac

`func (o *OpenApiDevicePortClients) SetDeviceMac(v string)`

SetDeviceMac sets DeviceMac field to given value.

### HasDeviceMac

`func (o *OpenApiDevicePortClients) HasDeviceMac() bool`

HasDeviceMac returns a boolean if a field has been set.

### GetPorts

`func (o *OpenApiDevicePortClients) GetPorts() []OpenApiPortClientSummary`

GetPorts returns the Ports field if non-nil, zero value otherwise.

### GetPortsOk

`func (o *OpenApiDevicePortClients) GetPortsOk() (*[]OpenApiPortClientSummary, bool)`

GetPortsOk returns a tuple with the Ports field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPorts

`func (o *OpenApiDevicePortClients) SetPorts(v []OpenApiPortClientSummary)`

SetPorts sets Ports field to given value.

### HasPorts

`func (o *OpenApiDevicePortClients) HasPorts() bool`

HasPorts returns a boolean if a field has been set.

### GetStack

`func (o *OpenApiDevicePortClients) GetStack() bool`

GetStack returns the Stack field if non-nil, zero value otherwise.

### GetStackOk

`func (o *OpenApiDevicePortClients) GetStackOk() (*bool, bool)`

GetStackOk returns a tuple with the Stack field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStack

`func (o *OpenApiDevicePortClients) SetStack(v bool)`

SetStack sets Stack field to given value.

### HasStack

`func (o *OpenApiDevicePortClients) HasStack() bool`

HasStack returns a boolean if a field has been set.

### GetStackId

`func (o *OpenApiDevicePortClients) GetStackId() string`

GetStackId returns the StackId field if non-nil, zero value otherwise.

### GetStackIdOk

`func (o *OpenApiDevicePortClients) GetStackIdOk() (*string, bool)`

GetStackIdOk returns a tuple with the StackId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStackId

`func (o *OpenApiDevicePortClients) SetStackId(v string)`

SetStackId sets StackId field to given value.

### HasStackId

`func (o *OpenApiDevicePortClients) HasStackId() bool`

HasStackId returns a boolean if a field has been set.

### GetTotalClientNum

`func (o *OpenApiDevicePortClients) GetTotalClientNum() int32`

GetTotalClientNum returns the TotalClientNum field if non-nil, zero value otherwise.

### GetTotalClientNumOk

`func (o *OpenApiDevicePortClients) GetTotalClientNumOk() (*int32, bool)`

GetTotalClientNumOk returns a tuple with the TotalClientNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalClientNum

`func (o *OpenApiDevicePortClients) SetTotalClientNum(v int32)`

SetTotalClientNum sets TotalClientNum field to given value.

### HasTotalClientNum

`func (o *OpenApiDevicePortClients) HasTotalClientNum() bool`

HasTotalClientNum returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


