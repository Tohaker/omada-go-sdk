# OswCableTestResultVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Length** | Pointer to **int32** | Cable length. | [optional] 
**LengthList** | Pointer to **[]int32** | Cable length List. | [optional] 
**Port** | Pointer to **int32** | Port | [optional] 
**StandardPort** | Pointer to [**OswStandPortVO**](OswStandPortVO.md) | Standard port | [optional] 
**State** | Pointer to **int32** | Cable state. It should be a value as follows: 0:OK  1:OPEN  2:short 3:crosstalk 4:unknown-error 5:not-support 6:openshort | [optional] 
**StateList** | Pointer to **[]int32** | Cable state List. Each item should be a value as follows: 0:OK  1:OPEN  2:short 3:crosstalk 4:unknown-error 5:not-support 6:openshort | [optional] 
**Timestamp** | Pointer to **int64** | Timestamp of the test result | [optional] 

## Methods

### NewOswCableTestResultVO

`func NewOswCableTestResultVO() *OswCableTestResultVO`

NewOswCableTestResultVO instantiates a new OswCableTestResultVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOswCableTestResultVOWithDefaults

`func NewOswCableTestResultVOWithDefaults() *OswCableTestResultVO`

NewOswCableTestResultVOWithDefaults instantiates a new OswCableTestResultVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLength

`func (o *OswCableTestResultVO) GetLength() int32`

GetLength returns the Length field if non-nil, zero value otherwise.

### GetLengthOk

`func (o *OswCableTestResultVO) GetLengthOk() (*int32, bool)`

GetLengthOk returns a tuple with the Length field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLength

`func (o *OswCableTestResultVO) SetLength(v int32)`

SetLength sets Length field to given value.

### HasLength

`func (o *OswCableTestResultVO) HasLength() bool`

HasLength returns a boolean if a field has been set.

### GetLengthList

`func (o *OswCableTestResultVO) GetLengthList() []int32`

GetLengthList returns the LengthList field if non-nil, zero value otherwise.

### GetLengthListOk

`func (o *OswCableTestResultVO) GetLengthListOk() (*[]int32, bool)`

GetLengthListOk returns a tuple with the LengthList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLengthList

`func (o *OswCableTestResultVO) SetLengthList(v []int32)`

SetLengthList sets LengthList field to given value.

### HasLengthList

`func (o *OswCableTestResultVO) HasLengthList() bool`

HasLengthList returns a boolean if a field has been set.

### GetPort

`func (o *OswCableTestResultVO) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *OswCableTestResultVO) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *OswCableTestResultVO) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *OswCableTestResultVO) HasPort() bool`

HasPort returns a boolean if a field has been set.

### GetStandardPort

`func (o *OswCableTestResultVO) GetStandardPort() OswStandPortVO`

GetStandardPort returns the StandardPort field if non-nil, zero value otherwise.

### GetStandardPortOk

`func (o *OswCableTestResultVO) GetStandardPortOk() (*OswStandPortVO, bool)`

GetStandardPortOk returns a tuple with the StandardPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStandardPort

`func (o *OswCableTestResultVO) SetStandardPort(v OswStandPortVO)`

SetStandardPort sets StandardPort field to given value.

### HasStandardPort

`func (o *OswCableTestResultVO) HasStandardPort() bool`

HasStandardPort returns a boolean if a field has been set.

### GetState

`func (o *OswCableTestResultVO) GetState() int32`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *OswCableTestResultVO) GetStateOk() (*int32, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *OswCableTestResultVO) SetState(v int32)`

SetState sets State field to given value.

### HasState

`func (o *OswCableTestResultVO) HasState() bool`

HasState returns a boolean if a field has been set.

### GetStateList

`func (o *OswCableTestResultVO) GetStateList() []int32`

GetStateList returns the StateList field if non-nil, zero value otherwise.

### GetStateListOk

`func (o *OswCableTestResultVO) GetStateListOk() (*[]int32, bool)`

GetStateListOk returns a tuple with the StateList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStateList

`func (o *OswCableTestResultVO) SetStateList(v []int32)`

SetStateList sets StateList field to given value.

### HasStateList

`func (o *OswCableTestResultVO) HasStateList() bool`

HasStateList returns a boolean if a field has been set.

### GetTimestamp

`func (o *OswCableTestResultVO) GetTimestamp() int64`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *OswCableTestResultVO) GetTimestampOk() (*int64, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *OswCableTestResultVO) SetTimestamp(v int64)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *OswCableTestResultVO) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


