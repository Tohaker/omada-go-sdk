# OperationResponseListVlanInterfaceVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ErrorCode** | Pointer to **int32** |  | [optional] 
**Msg** | Pointer to **string** |  | [optional] 
**Result** | Pointer to [**[]VlanInterfaceVO**](VlanInterfaceVO.md) |  | [optional] 

## Methods

### NewOperationResponseListVlanInterfaceVO

`func NewOperationResponseListVlanInterfaceVO() *OperationResponseListVlanInterfaceVO`

NewOperationResponseListVlanInterfaceVO instantiates a new OperationResponseListVlanInterfaceVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOperationResponseListVlanInterfaceVOWithDefaults

`func NewOperationResponseListVlanInterfaceVOWithDefaults() *OperationResponseListVlanInterfaceVO`

NewOperationResponseListVlanInterfaceVOWithDefaults instantiates a new OperationResponseListVlanInterfaceVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetErrorCode

`func (o *OperationResponseListVlanInterfaceVO) GetErrorCode() int32`

GetErrorCode returns the ErrorCode field if non-nil, zero value otherwise.

### GetErrorCodeOk

`func (o *OperationResponseListVlanInterfaceVO) GetErrorCodeOk() (*int32, bool)`

GetErrorCodeOk returns a tuple with the ErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorCode

`func (o *OperationResponseListVlanInterfaceVO) SetErrorCode(v int32)`

SetErrorCode sets ErrorCode field to given value.

### HasErrorCode

`func (o *OperationResponseListVlanInterfaceVO) HasErrorCode() bool`

HasErrorCode returns a boolean if a field has been set.

### GetMsg

`func (o *OperationResponseListVlanInterfaceVO) GetMsg() string`

GetMsg returns the Msg field if non-nil, zero value otherwise.

### GetMsgOk

`func (o *OperationResponseListVlanInterfaceVO) GetMsgOk() (*string, bool)`

GetMsgOk returns a tuple with the Msg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMsg

`func (o *OperationResponseListVlanInterfaceVO) SetMsg(v string)`

SetMsg sets Msg field to given value.

### HasMsg

`func (o *OperationResponseListVlanInterfaceVO) HasMsg() bool`

HasMsg returns a boolean if a field has been set.

### GetResult

`func (o *OperationResponseListVlanInterfaceVO) GetResult() []VlanInterfaceVO`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *OperationResponseListVlanInterfaceVO) GetResultOk() (*[]VlanInterfaceVO, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *OperationResponseListVlanInterfaceVO) SetResult(v []VlanInterfaceVO)`

SetResult sets Result field to given value.

### HasResult

`func (o *OperationResponseListVlanInterfaceVO) HasResult() bool`

HasResult returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


