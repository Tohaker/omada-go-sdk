# UrlLatencyVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Latency** | Pointer to **int32** | Latency of the URL | [optional] 
**Url** | Pointer to **string** | URL for latency detection | [optional] 

## Methods

### NewUrlLatencyVO

`func NewUrlLatencyVO() *UrlLatencyVO`

NewUrlLatencyVO instantiates a new UrlLatencyVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUrlLatencyVOWithDefaults

`func NewUrlLatencyVOWithDefaults() *UrlLatencyVO`

NewUrlLatencyVOWithDefaults instantiates a new UrlLatencyVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLatency

`func (o *UrlLatencyVO) GetLatency() int32`

GetLatency returns the Latency field if non-nil, zero value otherwise.

### GetLatencyOk

`func (o *UrlLatencyVO) GetLatencyOk() (*int32, bool)`

GetLatencyOk returns a tuple with the Latency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLatency

`func (o *UrlLatencyVO) SetLatency(v int32)`

SetLatency sets Latency field to given value.

### HasLatency

`func (o *UrlLatencyVO) HasLatency() bool`

HasLatency returns a boolean if a field has been set.

### GetUrl

`func (o *UrlLatencyVO) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *UrlLatencyVO) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *UrlLatencyVO) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *UrlLatencyVO) HasUrl() bool`

HasUrl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


