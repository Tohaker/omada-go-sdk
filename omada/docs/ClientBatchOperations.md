# ClientBatchOperations

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Operations** | [**[]ClientBatchOperationResult**](ClientBatchOperationResult.md) | Recoverable batch tasks with complete client results. Empty when none are retained. | 

## Methods

### NewClientBatchOperations

`func NewClientBatchOperations(operations []ClientBatchOperationResult, ) *ClientBatchOperations`

NewClientBatchOperations instantiates a new ClientBatchOperations object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientBatchOperationsWithDefaults

`func NewClientBatchOperationsWithDefaults() *ClientBatchOperations`

NewClientBatchOperationsWithDefaults instantiates a new ClientBatchOperations object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOperations

`func (o *ClientBatchOperations) GetOperations() []ClientBatchOperationResult`

GetOperations returns the Operations field if non-nil, zero value otherwise.

### GetOperationsOk

`func (o *ClientBatchOperations) GetOperationsOk() (*[]ClientBatchOperationResult, bool)`

GetOperationsOk returns a tuple with the Operations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperations

`func (o *ClientBatchOperations) SetOperations(v []ClientBatchOperationResult)`

SetOperations sets Operations field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


