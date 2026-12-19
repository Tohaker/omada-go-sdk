# OperationResponseMlagCccResultMap

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ErrorCode** | Pointer to **int32** |  | [optional] 
**Msg** | Pointer to **string** |  | [optional] 
**Result** | Pointer to [**map[string]OswMlagCccVO**](OswMlagCccVO.md) | MLAG CCC query result. The map key is the fixed string data, and the map value is the MLAG CCC information. | [optional] 

## Methods

### NewOperationResponseMlagCccResultMap

`func NewOperationResponseMlagCccResultMap() *OperationResponseMlagCccResultMap`

NewOperationResponseMlagCccResultMap instantiates a new OperationResponseMlagCccResultMap object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOperationResponseMlagCccResultMapWithDefaults

`func NewOperationResponseMlagCccResultMapWithDefaults() *OperationResponseMlagCccResultMap`

NewOperationResponseMlagCccResultMapWithDefaults instantiates a new OperationResponseMlagCccResultMap object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetErrorCode

`func (o *OperationResponseMlagCccResultMap) GetErrorCode() int32`

GetErrorCode returns the ErrorCode field if non-nil, zero value otherwise.

### GetErrorCodeOk

`func (o *OperationResponseMlagCccResultMap) GetErrorCodeOk() (*int32, bool)`

GetErrorCodeOk returns a tuple with the ErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorCode

`func (o *OperationResponseMlagCccResultMap) SetErrorCode(v int32)`

SetErrorCode sets ErrorCode field to given value.

### HasErrorCode

`func (o *OperationResponseMlagCccResultMap) HasErrorCode() bool`

HasErrorCode returns a boolean if a field has been set.

### GetMsg

`func (o *OperationResponseMlagCccResultMap) GetMsg() string`

GetMsg returns the Msg field if non-nil, zero value otherwise.

### GetMsgOk

`func (o *OperationResponseMlagCccResultMap) GetMsgOk() (*string, bool)`

GetMsgOk returns a tuple with the Msg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMsg

`func (o *OperationResponseMlagCccResultMap) SetMsg(v string)`

SetMsg sets Msg field to given value.

### HasMsg

`func (o *OperationResponseMlagCccResultMap) HasMsg() bool`

HasMsg returns a boolean if a field has been set.

### GetResult

`func (o *OperationResponseMlagCccResultMap) GetResult() map[string]OswMlagCccVO`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *OperationResponseMlagCccResultMap) GetResultOk() (*map[string]OswMlagCccVO, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *OperationResponseMlagCccResultMap) SetResult(v map[string]OswMlagCccVO)`

SetResult sets Result field to given value.

### HasResult

`func (o *OperationResponseMlagCccResultMap) HasResult() bool`

HasResult returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


