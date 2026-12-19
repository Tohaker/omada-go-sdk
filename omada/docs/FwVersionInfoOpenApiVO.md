# FwVersionInfoOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BadStatus** | Pointer to **int32** | Latest firmware version bad status, should be a value as follows: 0(normal), 1(critical), 2(revoked). | [optional] 
**Id** | Pointer to **string** | Model Identity. | [optional] 
**LatestVersion** | Pointer to **string** | Available latest firmware version to update. | [optional] 

## Methods

### NewFwVersionInfoOpenApiVO

`func NewFwVersionInfoOpenApiVO() *FwVersionInfoOpenApiVO`

NewFwVersionInfoOpenApiVO instantiates a new FwVersionInfoOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFwVersionInfoOpenApiVOWithDefaults

`func NewFwVersionInfoOpenApiVOWithDefaults() *FwVersionInfoOpenApiVO`

NewFwVersionInfoOpenApiVOWithDefaults instantiates a new FwVersionInfoOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBadStatus

`func (o *FwVersionInfoOpenApiVO) GetBadStatus() int32`

GetBadStatus returns the BadStatus field if non-nil, zero value otherwise.

### GetBadStatusOk

`func (o *FwVersionInfoOpenApiVO) GetBadStatusOk() (*int32, bool)`

GetBadStatusOk returns a tuple with the BadStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBadStatus

`func (o *FwVersionInfoOpenApiVO) SetBadStatus(v int32)`

SetBadStatus sets BadStatus field to given value.

### HasBadStatus

`func (o *FwVersionInfoOpenApiVO) HasBadStatus() bool`

HasBadStatus returns a boolean if a field has been set.

### GetId

`func (o *FwVersionInfoOpenApiVO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *FwVersionInfoOpenApiVO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *FwVersionInfoOpenApiVO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *FwVersionInfoOpenApiVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLatestVersion

`func (o *FwVersionInfoOpenApiVO) GetLatestVersion() string`

GetLatestVersion returns the LatestVersion field if non-nil, zero value otherwise.

### GetLatestVersionOk

`func (o *FwVersionInfoOpenApiVO) GetLatestVersionOk() (*string, bool)`

GetLatestVersionOk returns a tuple with the LatestVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLatestVersion

`func (o *FwVersionInfoOpenApiVO) SetLatestVersion(v string)`

SetLatestVersion sets LatestVersion field to given value.

### HasLatestVersion

`func (o *FwVersionInfoOpenApiVO) HasLatestVersion() bool`

HasLatestVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


