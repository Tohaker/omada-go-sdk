# BatchAdopt

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AdoptStartTime** | Pointer to **int64** | Batch adopt start time, as a Unix timestamp in milliseconds. | [optional] 
**BatchAdoptId** | Pointer to **string** | Identifier of the batch adopt operation. | [optional] 

## Methods

### NewBatchAdopt

`func NewBatchAdopt() *BatchAdopt`

NewBatchAdopt instantiates a new BatchAdopt object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBatchAdoptWithDefaults

`func NewBatchAdoptWithDefaults() *BatchAdopt`

NewBatchAdoptWithDefaults instantiates a new BatchAdopt object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAdoptStartTime

`func (o *BatchAdopt) GetAdoptStartTime() int64`

GetAdoptStartTime returns the AdoptStartTime field if non-nil, zero value otherwise.

### GetAdoptStartTimeOk

`func (o *BatchAdopt) GetAdoptStartTimeOk() (*int64, bool)`

GetAdoptStartTimeOk returns a tuple with the AdoptStartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdoptStartTime

`func (o *BatchAdopt) SetAdoptStartTime(v int64)`

SetAdoptStartTime sets AdoptStartTime field to given value.

### HasAdoptStartTime

`func (o *BatchAdopt) HasAdoptStartTime() bool`

HasAdoptStartTime returns a boolean if a field has been set.

### GetBatchAdoptId

`func (o *BatchAdopt) GetBatchAdoptId() string`

GetBatchAdoptId returns the BatchAdoptId field if non-nil, zero value otherwise.

### GetBatchAdoptIdOk

`func (o *BatchAdopt) GetBatchAdoptIdOk() (*string, bool)`

GetBatchAdoptIdOk returns a tuple with the BatchAdoptId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatchAdoptId

`func (o *BatchAdopt) SetBatchAdoptId(v string)`

SetBatchAdoptId sets BatchAdoptId field to given value.

### HasBatchAdoptId

`func (o *BatchAdopt) HasBatchAdoptId() bool`

HasBatchAdoptId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


