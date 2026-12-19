# ClientBatchOperationResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CompletedCount** | **int32** | Clients with all associated operations finished, including failures. | 
**Items** | [**[]ClientBatchOperationResultItem**](ClientBatchOperationResultItem.md) | Full client results in recovery responses; changed items in socket messages. | 
**OperationType** | **string** | Batch operation type. Supported values: BLOCK, UNBLOCK, RECONNECT, AUTHORIZE, UNAUTHORIZE, FORGET, CONFIG. | 
**TotalCount** | **int32** | Unique client count; equals items length for a recovery snapshot. | 

## Methods

### NewClientBatchOperationResult

`func NewClientBatchOperationResult(completedCount int32, items []ClientBatchOperationResultItem, operationType string, totalCount int32, ) *ClientBatchOperationResult`

NewClientBatchOperationResult instantiates a new ClientBatchOperationResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientBatchOperationResultWithDefaults

`func NewClientBatchOperationResultWithDefaults() *ClientBatchOperationResult`

NewClientBatchOperationResultWithDefaults instantiates a new ClientBatchOperationResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompletedCount

`func (o *ClientBatchOperationResult) GetCompletedCount() int32`

GetCompletedCount returns the CompletedCount field if non-nil, zero value otherwise.

### GetCompletedCountOk

`func (o *ClientBatchOperationResult) GetCompletedCountOk() (*int32, bool)`

GetCompletedCountOk returns a tuple with the CompletedCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompletedCount

`func (o *ClientBatchOperationResult) SetCompletedCount(v int32)`

SetCompletedCount sets CompletedCount field to given value.


### GetItems

`func (o *ClientBatchOperationResult) GetItems() []ClientBatchOperationResultItem`

GetItems returns the Items field if non-nil, zero value otherwise.

### GetItemsOk

`func (o *ClientBatchOperationResult) GetItemsOk() (*[]ClientBatchOperationResultItem, bool)`

GetItemsOk returns a tuple with the Items field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItems

`func (o *ClientBatchOperationResult) SetItems(v []ClientBatchOperationResultItem)`

SetItems sets Items field to given value.


### GetOperationType

`func (o *ClientBatchOperationResult) GetOperationType() string`

GetOperationType returns the OperationType field if non-nil, zero value otherwise.

### GetOperationTypeOk

`func (o *ClientBatchOperationResult) GetOperationTypeOk() (*string, bool)`

GetOperationTypeOk returns a tuple with the OperationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperationType

`func (o *ClientBatchOperationResult) SetOperationType(v string)`

SetOperationType sets OperationType field to given value.


### GetTotalCount

`func (o *ClientBatchOperationResult) GetTotalCount() int32`

GetTotalCount returns the TotalCount field if non-nil, zero value otherwise.

### GetTotalCountOk

`func (o *ClientBatchOperationResult) GetTotalCountOk() (*int32, bool)`

GetTotalCountOk returns a tuple with the TotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCount

`func (o *ClientBatchOperationResult) SetTotalCount(v int32)`

SetTotalCount sets TotalCount field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


