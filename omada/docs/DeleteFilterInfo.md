# DeleteFilterInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SearchKey** | Pointer to **string** | Searching key for clients to delete, Searching by: client mac, client name, ssid name, network name. | [optional] 
**TimeEnd** | **int64** | End timestamp, in seconds, such as 1682000000. | 
**TimeStart** | **int64** | Start timestamp, in seconds, such as 1682000000. | 

## Methods

### NewDeleteFilterInfo

`func NewDeleteFilterInfo(timeEnd int64, timeStart int64, ) *DeleteFilterInfo`

NewDeleteFilterInfo instantiates a new DeleteFilterInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeleteFilterInfoWithDefaults

`func NewDeleteFilterInfoWithDefaults() *DeleteFilterInfo`

NewDeleteFilterInfoWithDefaults instantiates a new DeleteFilterInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSearchKey

`func (o *DeleteFilterInfo) GetSearchKey() string`

GetSearchKey returns the SearchKey field if non-nil, zero value otherwise.

### GetSearchKeyOk

`func (o *DeleteFilterInfo) GetSearchKeyOk() (*string, bool)`

GetSearchKeyOk returns a tuple with the SearchKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchKey

`func (o *DeleteFilterInfo) SetSearchKey(v string)`

SetSearchKey sets SearchKey field to given value.

### HasSearchKey

`func (o *DeleteFilterInfo) HasSearchKey() bool`

HasSearchKey returns a boolean if a field has been set.

### GetTimeEnd

`func (o *DeleteFilterInfo) GetTimeEnd() int64`

GetTimeEnd returns the TimeEnd field if non-nil, zero value otherwise.

### GetTimeEndOk

`func (o *DeleteFilterInfo) GetTimeEndOk() (*int64, bool)`

GetTimeEndOk returns a tuple with the TimeEnd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeEnd

`func (o *DeleteFilterInfo) SetTimeEnd(v int64)`

SetTimeEnd sets TimeEnd field to given value.


### GetTimeStart

`func (o *DeleteFilterInfo) GetTimeStart() int64`

GetTimeStart returns the TimeStart field if non-nil, zero value otherwise.

### GetTimeStartOk

`func (o *DeleteFilterInfo) GetTimeStartOk() (*int64, bool)`

GetTimeStartOk returns a tuple with the TimeStart field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeStart

`func (o *DeleteFilterInfo) SetTimeStart(v int64)`

SetTimeStart sets TimeStart field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


