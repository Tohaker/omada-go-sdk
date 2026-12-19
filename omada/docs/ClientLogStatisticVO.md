# ClientLogStatisticVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Client** | Pointer to **int64** | Number of client log events in the client module. | [optional] 
**Device** | Pointer to **int64** | Number of client log events in the device module. | [optional] 
**Operation** | Pointer to **int64** | Number of client log events in the operation module. | [optional] 
**System** | Pointer to **int64** | Number of client log events in the system module. | [optional] 

## Methods

### NewClientLogStatisticVO

`func NewClientLogStatisticVO() *ClientLogStatisticVO`

NewClientLogStatisticVO instantiates a new ClientLogStatisticVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientLogStatisticVOWithDefaults

`func NewClientLogStatisticVOWithDefaults() *ClientLogStatisticVO`

NewClientLogStatisticVOWithDefaults instantiates a new ClientLogStatisticVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClient

`func (o *ClientLogStatisticVO) GetClient() int64`

GetClient returns the Client field if non-nil, zero value otherwise.

### GetClientOk

`func (o *ClientLogStatisticVO) GetClientOk() (*int64, bool)`

GetClientOk returns a tuple with the Client field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClient

`func (o *ClientLogStatisticVO) SetClient(v int64)`

SetClient sets Client field to given value.

### HasClient

`func (o *ClientLogStatisticVO) HasClient() bool`

HasClient returns a boolean if a field has been set.

### GetDevice

`func (o *ClientLogStatisticVO) GetDevice() int64`

GetDevice returns the Device field if non-nil, zero value otherwise.

### GetDeviceOk

`func (o *ClientLogStatisticVO) GetDeviceOk() (*int64, bool)`

GetDeviceOk returns a tuple with the Device field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevice

`func (o *ClientLogStatisticVO) SetDevice(v int64)`

SetDevice sets Device field to given value.

### HasDevice

`func (o *ClientLogStatisticVO) HasDevice() bool`

HasDevice returns a boolean if a field has been set.

### GetOperation

`func (o *ClientLogStatisticVO) GetOperation() int64`

GetOperation returns the Operation field if non-nil, zero value otherwise.

### GetOperationOk

`func (o *ClientLogStatisticVO) GetOperationOk() (*int64, bool)`

GetOperationOk returns a tuple with the Operation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperation

`func (o *ClientLogStatisticVO) SetOperation(v int64)`

SetOperation sets Operation field to given value.

### HasOperation

`func (o *ClientLogStatisticVO) HasOperation() bool`

HasOperation returns a boolean if a field has been set.

### GetSystem

`func (o *ClientLogStatisticVO) GetSystem() int64`

GetSystem returns the System field if non-nil, zero value otherwise.

### GetSystemOk

`func (o *ClientLogStatisticVO) GetSystemOk() (*int64, bool)`

GetSystemOk returns a tuple with the System field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystem

`func (o *ClientLogStatisticVO) SetSystem(v int64)`

SetSystem sets System field to given value.

### HasSystem

`func (o *ClientLogStatisticVO) HasSystem() bool`

HasSystem returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


