# BatchAdoptGridVOBatchAdoptResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AdoptCompleteNum** | Pointer to **int32** | Number of devices whose batch adopt processing has completed. | [optional] 
**AdoptStartTime** | Pointer to **int64** | Batch adopt start time, as a Unix timestamp in milliseconds. | [optional] 
**AdoptSuccessNum** | Pointer to **int32** | Number of devices adopted successfully. | [optional] 
**AdoptTotalNum** | Pointer to **int32** | Total number of devices included in the batch adopt operation. | [optional] 
**AdoptingFailedNum** | Pointer to **int32** | Number of devices whose adoption failed. | [optional] 
**AdoptingNum** | Pointer to **int32** | Number of devices currently being adopted. | [optional] 
**BatchAdoptId** | Pointer to **string** | Identifier of the batch adopt operation. | [optional] 
**CurrentPage** | Pointer to **int32** | Current page number. | [optional] 
**CurrentSize** | Pointer to **int32** | Number of entries per page. | [optional] 
**Data** | Pointer to [**[]BatchAdoptResult**](BatchAdoptResult.md) | Items on the current page. | [optional] 
**TotalRows** | Pointer to **int64** | Total rows of all items. | [optional] 

## Methods

### NewBatchAdoptGridVOBatchAdoptResult

`func NewBatchAdoptGridVOBatchAdoptResult() *BatchAdoptGridVOBatchAdoptResult`

NewBatchAdoptGridVOBatchAdoptResult instantiates a new BatchAdoptGridVOBatchAdoptResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBatchAdoptGridVOBatchAdoptResultWithDefaults

`func NewBatchAdoptGridVOBatchAdoptResultWithDefaults() *BatchAdoptGridVOBatchAdoptResult`

NewBatchAdoptGridVOBatchAdoptResultWithDefaults instantiates a new BatchAdoptGridVOBatchAdoptResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAdoptCompleteNum

`func (o *BatchAdoptGridVOBatchAdoptResult) GetAdoptCompleteNum() int32`

GetAdoptCompleteNum returns the AdoptCompleteNum field if non-nil, zero value otherwise.

### GetAdoptCompleteNumOk

`func (o *BatchAdoptGridVOBatchAdoptResult) GetAdoptCompleteNumOk() (*int32, bool)`

GetAdoptCompleteNumOk returns a tuple with the AdoptCompleteNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdoptCompleteNum

`func (o *BatchAdoptGridVOBatchAdoptResult) SetAdoptCompleteNum(v int32)`

SetAdoptCompleteNum sets AdoptCompleteNum field to given value.

### HasAdoptCompleteNum

`func (o *BatchAdoptGridVOBatchAdoptResult) HasAdoptCompleteNum() bool`

HasAdoptCompleteNum returns a boolean if a field has been set.

### GetAdoptStartTime

`func (o *BatchAdoptGridVOBatchAdoptResult) GetAdoptStartTime() int64`

GetAdoptStartTime returns the AdoptStartTime field if non-nil, zero value otherwise.

### GetAdoptStartTimeOk

`func (o *BatchAdoptGridVOBatchAdoptResult) GetAdoptStartTimeOk() (*int64, bool)`

GetAdoptStartTimeOk returns a tuple with the AdoptStartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdoptStartTime

`func (o *BatchAdoptGridVOBatchAdoptResult) SetAdoptStartTime(v int64)`

SetAdoptStartTime sets AdoptStartTime field to given value.

### HasAdoptStartTime

`func (o *BatchAdoptGridVOBatchAdoptResult) HasAdoptStartTime() bool`

HasAdoptStartTime returns a boolean if a field has been set.

### GetAdoptSuccessNum

`func (o *BatchAdoptGridVOBatchAdoptResult) GetAdoptSuccessNum() int32`

GetAdoptSuccessNum returns the AdoptSuccessNum field if non-nil, zero value otherwise.

### GetAdoptSuccessNumOk

`func (o *BatchAdoptGridVOBatchAdoptResult) GetAdoptSuccessNumOk() (*int32, bool)`

GetAdoptSuccessNumOk returns a tuple with the AdoptSuccessNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdoptSuccessNum

`func (o *BatchAdoptGridVOBatchAdoptResult) SetAdoptSuccessNum(v int32)`

SetAdoptSuccessNum sets AdoptSuccessNum field to given value.

### HasAdoptSuccessNum

`func (o *BatchAdoptGridVOBatchAdoptResult) HasAdoptSuccessNum() bool`

HasAdoptSuccessNum returns a boolean if a field has been set.

### GetAdoptTotalNum

`func (o *BatchAdoptGridVOBatchAdoptResult) GetAdoptTotalNum() int32`

GetAdoptTotalNum returns the AdoptTotalNum field if non-nil, zero value otherwise.

### GetAdoptTotalNumOk

`func (o *BatchAdoptGridVOBatchAdoptResult) GetAdoptTotalNumOk() (*int32, bool)`

GetAdoptTotalNumOk returns a tuple with the AdoptTotalNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdoptTotalNum

`func (o *BatchAdoptGridVOBatchAdoptResult) SetAdoptTotalNum(v int32)`

SetAdoptTotalNum sets AdoptTotalNum field to given value.

### HasAdoptTotalNum

`func (o *BatchAdoptGridVOBatchAdoptResult) HasAdoptTotalNum() bool`

HasAdoptTotalNum returns a boolean if a field has been set.

### GetAdoptingFailedNum

`func (o *BatchAdoptGridVOBatchAdoptResult) GetAdoptingFailedNum() int32`

GetAdoptingFailedNum returns the AdoptingFailedNum field if non-nil, zero value otherwise.

### GetAdoptingFailedNumOk

`func (o *BatchAdoptGridVOBatchAdoptResult) GetAdoptingFailedNumOk() (*int32, bool)`

GetAdoptingFailedNumOk returns a tuple with the AdoptingFailedNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdoptingFailedNum

`func (o *BatchAdoptGridVOBatchAdoptResult) SetAdoptingFailedNum(v int32)`

SetAdoptingFailedNum sets AdoptingFailedNum field to given value.

### HasAdoptingFailedNum

`func (o *BatchAdoptGridVOBatchAdoptResult) HasAdoptingFailedNum() bool`

HasAdoptingFailedNum returns a boolean if a field has been set.

### GetAdoptingNum

`func (o *BatchAdoptGridVOBatchAdoptResult) GetAdoptingNum() int32`

GetAdoptingNum returns the AdoptingNum field if non-nil, zero value otherwise.

### GetAdoptingNumOk

`func (o *BatchAdoptGridVOBatchAdoptResult) GetAdoptingNumOk() (*int32, bool)`

GetAdoptingNumOk returns a tuple with the AdoptingNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdoptingNum

`func (o *BatchAdoptGridVOBatchAdoptResult) SetAdoptingNum(v int32)`

SetAdoptingNum sets AdoptingNum field to given value.

### HasAdoptingNum

`func (o *BatchAdoptGridVOBatchAdoptResult) HasAdoptingNum() bool`

HasAdoptingNum returns a boolean if a field has been set.

### GetBatchAdoptId

`func (o *BatchAdoptGridVOBatchAdoptResult) GetBatchAdoptId() string`

GetBatchAdoptId returns the BatchAdoptId field if non-nil, zero value otherwise.

### GetBatchAdoptIdOk

`func (o *BatchAdoptGridVOBatchAdoptResult) GetBatchAdoptIdOk() (*string, bool)`

GetBatchAdoptIdOk returns a tuple with the BatchAdoptId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatchAdoptId

`func (o *BatchAdoptGridVOBatchAdoptResult) SetBatchAdoptId(v string)`

SetBatchAdoptId sets BatchAdoptId field to given value.

### HasBatchAdoptId

`func (o *BatchAdoptGridVOBatchAdoptResult) HasBatchAdoptId() bool`

HasBatchAdoptId returns a boolean if a field has been set.

### GetCurrentPage

`func (o *BatchAdoptGridVOBatchAdoptResult) GetCurrentPage() int32`

GetCurrentPage returns the CurrentPage field if non-nil, zero value otherwise.

### GetCurrentPageOk

`func (o *BatchAdoptGridVOBatchAdoptResult) GetCurrentPageOk() (*int32, bool)`

GetCurrentPageOk returns a tuple with the CurrentPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPage

`func (o *BatchAdoptGridVOBatchAdoptResult) SetCurrentPage(v int32)`

SetCurrentPage sets CurrentPage field to given value.

### HasCurrentPage

`func (o *BatchAdoptGridVOBatchAdoptResult) HasCurrentPage() bool`

HasCurrentPage returns a boolean if a field has been set.

### GetCurrentSize

`func (o *BatchAdoptGridVOBatchAdoptResult) GetCurrentSize() int32`

GetCurrentSize returns the CurrentSize field if non-nil, zero value otherwise.

### GetCurrentSizeOk

`func (o *BatchAdoptGridVOBatchAdoptResult) GetCurrentSizeOk() (*int32, bool)`

GetCurrentSizeOk returns a tuple with the CurrentSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSize

`func (o *BatchAdoptGridVOBatchAdoptResult) SetCurrentSize(v int32)`

SetCurrentSize sets CurrentSize field to given value.

### HasCurrentSize

`func (o *BatchAdoptGridVOBatchAdoptResult) HasCurrentSize() bool`

HasCurrentSize returns a boolean if a field has been set.

### GetData

`func (o *BatchAdoptGridVOBatchAdoptResult) GetData() []BatchAdoptResult`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *BatchAdoptGridVOBatchAdoptResult) GetDataOk() (*[]BatchAdoptResult, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *BatchAdoptGridVOBatchAdoptResult) SetData(v []BatchAdoptResult)`

SetData sets Data field to given value.

### HasData

`func (o *BatchAdoptGridVOBatchAdoptResult) HasData() bool`

HasData returns a boolean if a field has been set.

### GetTotalRows

`func (o *BatchAdoptGridVOBatchAdoptResult) GetTotalRows() int64`

GetTotalRows returns the TotalRows field if non-nil, zero value otherwise.

### GetTotalRowsOk

`func (o *BatchAdoptGridVOBatchAdoptResult) GetTotalRowsOk() (*int64, bool)`

GetTotalRowsOk returns a tuple with the TotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRows

`func (o *BatchAdoptGridVOBatchAdoptResult) SetTotalRows(v int64)`

SetTotalRows sets TotalRows field to given value.

### HasTotalRows

`func (o *BatchAdoptGridVOBatchAdoptResult) HasTotalRows() bool`

HasTotalRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


