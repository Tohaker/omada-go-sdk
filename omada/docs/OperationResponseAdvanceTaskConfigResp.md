# OperationResponseAdvanceTaskConfigResp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ErrorCode** | Pointer to **int32** |  | [optional] 
**Msg** | Pointer to **string** |  | [optional] 
**Result** | Pointer to [**AdvanceTaskConfigResp**](AdvanceTaskConfigResp.md) |  | [optional] 

## Methods

### NewOperationResponseAdvanceTaskConfigResp

`func NewOperationResponseAdvanceTaskConfigResp() *OperationResponseAdvanceTaskConfigResp`

NewOperationResponseAdvanceTaskConfigResp instantiates a new OperationResponseAdvanceTaskConfigResp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOperationResponseAdvanceTaskConfigRespWithDefaults

`func NewOperationResponseAdvanceTaskConfigRespWithDefaults() *OperationResponseAdvanceTaskConfigResp`

NewOperationResponseAdvanceTaskConfigRespWithDefaults instantiates a new OperationResponseAdvanceTaskConfigResp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetErrorCode

`func (o *OperationResponseAdvanceTaskConfigResp) GetErrorCode() int32`

GetErrorCode returns the ErrorCode field if non-nil, zero value otherwise.

### GetErrorCodeOk

`func (o *OperationResponseAdvanceTaskConfigResp) GetErrorCodeOk() (*int32, bool)`

GetErrorCodeOk returns a tuple with the ErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorCode

`func (o *OperationResponseAdvanceTaskConfigResp) SetErrorCode(v int32)`

SetErrorCode sets ErrorCode field to given value.

### HasErrorCode

`func (o *OperationResponseAdvanceTaskConfigResp) HasErrorCode() bool`

HasErrorCode returns a boolean if a field has been set.

### GetMsg

`func (o *OperationResponseAdvanceTaskConfigResp) GetMsg() string`

GetMsg returns the Msg field if non-nil, zero value otherwise.

### GetMsgOk

`func (o *OperationResponseAdvanceTaskConfigResp) GetMsgOk() (*string, bool)`

GetMsgOk returns a tuple with the Msg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMsg

`func (o *OperationResponseAdvanceTaskConfigResp) SetMsg(v string)`

SetMsg sets Msg field to given value.

### HasMsg

`func (o *OperationResponseAdvanceTaskConfigResp) HasMsg() bool`

HasMsg returns a boolean if a field has been set.

### GetResult

`func (o *OperationResponseAdvanceTaskConfigResp) GetResult() AdvanceTaskConfigResp`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *OperationResponseAdvanceTaskConfigResp) GetResultOk() (*AdvanceTaskConfigResp, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *OperationResponseAdvanceTaskConfigResp) SetResult(v AdvanceTaskConfigResp)`

SetResult sets Result field to given value.

### HasResult

`func (o *OperationResponseAdvanceTaskConfigResp) HasResult() bool`

HasResult returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


