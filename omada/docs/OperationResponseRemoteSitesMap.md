# OperationResponseRemoteSitesMap

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ErrorCode** | Pointer to **int32** |  | [optional] 
**Msg** | Pointer to **string** |  | [optional] 
**Result** | Pointer to **map[string]map[string]interface{}** | Remote site list. The map key is the fixed string data, and the map value is the list of remote sites. | [optional] 

## Methods

### NewOperationResponseRemoteSitesMap

`func NewOperationResponseRemoteSitesMap() *OperationResponseRemoteSitesMap`

NewOperationResponseRemoteSitesMap instantiates a new OperationResponseRemoteSitesMap object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOperationResponseRemoteSitesMapWithDefaults

`func NewOperationResponseRemoteSitesMapWithDefaults() *OperationResponseRemoteSitesMap`

NewOperationResponseRemoteSitesMapWithDefaults instantiates a new OperationResponseRemoteSitesMap object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetErrorCode

`func (o *OperationResponseRemoteSitesMap) GetErrorCode() int32`

GetErrorCode returns the ErrorCode field if non-nil, zero value otherwise.

### GetErrorCodeOk

`func (o *OperationResponseRemoteSitesMap) GetErrorCodeOk() (*int32, bool)`

GetErrorCodeOk returns a tuple with the ErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorCode

`func (o *OperationResponseRemoteSitesMap) SetErrorCode(v int32)`

SetErrorCode sets ErrorCode field to given value.

### HasErrorCode

`func (o *OperationResponseRemoteSitesMap) HasErrorCode() bool`

HasErrorCode returns a boolean if a field has been set.

### GetMsg

`func (o *OperationResponseRemoteSitesMap) GetMsg() string`

GetMsg returns the Msg field if non-nil, zero value otherwise.

### GetMsgOk

`func (o *OperationResponseRemoteSitesMap) GetMsgOk() (*string, bool)`

GetMsgOk returns a tuple with the Msg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMsg

`func (o *OperationResponseRemoteSitesMap) SetMsg(v string)`

SetMsg sets Msg field to given value.

### HasMsg

`func (o *OperationResponseRemoteSitesMap) HasMsg() bool`

HasMsg returns a boolean if a field has been set.

### GetResult

`func (o *OperationResponseRemoteSitesMap) GetResult() map[string]map[string]interface{}`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *OperationResponseRemoteSitesMap) GetResultOk() (*map[string]map[string]interface{}, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *OperationResponseRemoteSitesMap) SetResult(v map[string]map[string]interface{})`

SetResult sets Result field to given value.

### HasResult

`func (o *OperationResponseRemoteSitesMap) HasResult() bool`

HasResult returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


