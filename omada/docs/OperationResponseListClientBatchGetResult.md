# OperationResponseListClientBatchGetResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ErrorCode** | Pointer to **int32** |  | [optional] 
**Msg** | Pointer to **string** |  | [optional] 
**Result** | Pointer to [**[]ClientBatchGetResult**](ClientBatchGetResult.md) |  | [optional] 

## Methods

### NewOperationResponseListClientBatchGetResult

`func NewOperationResponseListClientBatchGetResult() *OperationResponseListClientBatchGetResult`

NewOperationResponseListClientBatchGetResult instantiates a new OperationResponseListClientBatchGetResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOperationResponseListClientBatchGetResultWithDefaults

`func NewOperationResponseListClientBatchGetResultWithDefaults() *OperationResponseListClientBatchGetResult`

NewOperationResponseListClientBatchGetResultWithDefaults instantiates a new OperationResponseListClientBatchGetResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetErrorCode

`func (o *OperationResponseListClientBatchGetResult) GetErrorCode() int32`

GetErrorCode returns the ErrorCode field if non-nil, zero value otherwise.

### GetErrorCodeOk

`func (o *OperationResponseListClientBatchGetResult) GetErrorCodeOk() (*int32, bool)`

GetErrorCodeOk returns a tuple with the ErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorCode

`func (o *OperationResponseListClientBatchGetResult) SetErrorCode(v int32)`

SetErrorCode sets ErrorCode field to given value.

### HasErrorCode

`func (o *OperationResponseListClientBatchGetResult) HasErrorCode() bool`

HasErrorCode returns a boolean if a field has been set.

### GetMsg

`func (o *OperationResponseListClientBatchGetResult) GetMsg() string`

GetMsg returns the Msg field if non-nil, zero value otherwise.

### GetMsgOk

`func (o *OperationResponseListClientBatchGetResult) GetMsgOk() (*string, bool)`

GetMsgOk returns a tuple with the Msg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMsg

`func (o *OperationResponseListClientBatchGetResult) SetMsg(v string)`

SetMsg sets Msg field to given value.

### HasMsg

`func (o *OperationResponseListClientBatchGetResult) HasMsg() bool`

HasMsg returns a boolean if a field has been set.

### GetResult

`func (o *OperationResponseListClientBatchGetResult) GetResult() []ClientBatchGetResult`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *OperationResponseListClientBatchGetResult) GetResultOk() (*[]ClientBatchGetResult, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *OperationResponseListClientBatchGetResult) SetResult(v []ClientBatchGetResult)`

SetResult sets Result field to given value.

### HasResult

`func (o *OperationResponseListClientBatchGetResult) HasResult() bool`

HasResult returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


