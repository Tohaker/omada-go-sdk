# OperationResponseListBaseDeviceStatDTO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ErrorCode** | Pointer to **int32** |  | [optional] 
**Msg** | Pointer to **string** |  | [optional] 
**Result** | Pointer to [**[]BaseDeviceStatDTO**](BaseDeviceStatDTO.md) |  | [optional] 

## Methods

### NewOperationResponseListBaseDeviceStatDTO

`func NewOperationResponseListBaseDeviceStatDTO() *OperationResponseListBaseDeviceStatDTO`

NewOperationResponseListBaseDeviceStatDTO instantiates a new OperationResponseListBaseDeviceStatDTO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOperationResponseListBaseDeviceStatDTOWithDefaults

`func NewOperationResponseListBaseDeviceStatDTOWithDefaults() *OperationResponseListBaseDeviceStatDTO`

NewOperationResponseListBaseDeviceStatDTOWithDefaults instantiates a new OperationResponseListBaseDeviceStatDTO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetErrorCode

`func (o *OperationResponseListBaseDeviceStatDTO) GetErrorCode() int32`

GetErrorCode returns the ErrorCode field if non-nil, zero value otherwise.

### GetErrorCodeOk

`func (o *OperationResponseListBaseDeviceStatDTO) GetErrorCodeOk() (*int32, bool)`

GetErrorCodeOk returns a tuple with the ErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorCode

`func (o *OperationResponseListBaseDeviceStatDTO) SetErrorCode(v int32)`

SetErrorCode sets ErrorCode field to given value.

### HasErrorCode

`func (o *OperationResponseListBaseDeviceStatDTO) HasErrorCode() bool`

HasErrorCode returns a boolean if a field has been set.

### GetMsg

`func (o *OperationResponseListBaseDeviceStatDTO) GetMsg() string`

GetMsg returns the Msg field if non-nil, zero value otherwise.

### GetMsgOk

`func (o *OperationResponseListBaseDeviceStatDTO) GetMsgOk() (*string, bool)`

GetMsgOk returns a tuple with the Msg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMsg

`func (o *OperationResponseListBaseDeviceStatDTO) SetMsg(v string)`

SetMsg sets Msg field to given value.

### HasMsg

`func (o *OperationResponseListBaseDeviceStatDTO) HasMsg() bool`

HasMsg returns a boolean if a field has been set.

### GetResult

`func (o *OperationResponseListBaseDeviceStatDTO) GetResult() []BaseDeviceStatDTO`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *OperationResponseListBaseDeviceStatDTO) GetResultOk() (*[]BaseDeviceStatDTO, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *OperationResponseListBaseDeviceStatDTO) SetResult(v []BaseDeviceStatDTO)`

SetResult sets Result field to given value.

### HasResult

`func (o *OperationResponseListBaseDeviceStatDTO) HasResult() bool`

HasResult returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


